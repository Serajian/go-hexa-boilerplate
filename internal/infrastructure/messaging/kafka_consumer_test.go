package messaging

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/IBM/sarama"
)

// fakeSession records the offsets it is asked to mark.
type fakeSession struct {
	sarama.ConsumerGroupSession
	ctx    context.Context
	marked []int64
}

func (s *fakeSession) Context() context.Context { return s.ctx }

func (s *fakeSession) MarkMessage(msg *sarama.ConsumerMessage, _ string) {
	s.marked = append(s.marked, msg.Offset)
}

// fakeClaim hands out the messages of its channel.
type fakeClaim struct {
	sarama.ConsumerGroupClaim
	msgs chan *sarama.ConsumerMessage
}

func (c fakeClaim) Messages() <-chan *sarama.ConsumerMessage { return c.msgs }

// spyDeadLetters records the offsets and causes it is given and returns err.
type spyDeadLetters struct {
	err     error
	offsets []int64
	causes  []error
}

func (d *spyDeadLetters) DeadLetter(
	_ context.Context,
	msg *sarama.ConsumerMessage,
	cause error,
) error {
	d.offsets = append(d.offsets, msg.Offset)
	d.causes = append(d.causes, cause)
	return d.err
}

// claimOf returns a closed claim holding one message per value, at offsets
// 1, 2, ... on topic "t".
func claimOf(values ...string) fakeClaim {
	msgs := make(chan *sarama.ConsumerMessage, len(values))
	for i, v := range values {
		msgs <- &sarama.ConsumerMessage{Topic: "t", Offset: int64(i + 1), Value: []byte(v)}
	}
	close(msgs)
	return fakeClaim{msgs: msgs}
}

// handlerOn returns a handler for "t" that counts its calls by value and fails
// for "bad" and panics for "panic".
func handlerOn(calls map[string]int) *Router {
	router := NewRouter()
	router.Handle("t", func(_ context.Context, _, value []byte, _ map[string]string) error {
		calls[string(value)]++
		switch string(value) {
		case "bad":
			return errCannotHandle
		case "panic":
			panic("boom")
		}
		return nil
	})
	return router
}

var errCannotHandle = errors.New("cannot handle")

func TestConsumeClaimRetriesAFailingMessageThenDeadLettersAndMarksIt(t *testing.T) {
	t.Parallel()
	calls := map[string]int{}
	dlt := &spyDeadLetters{}
	h := groupHandler{log: logger.Nop(), router: handlerOn(calls), deadLetters: dlt}
	session := &fakeSession{ctx: context.Background()}

	if err := h.ConsumeClaim(session, claimOf("bad", "ok")); err != nil {
		t.Fatalf("ConsumeClaim returned error %v", err)
	}
	if calls["bad"] != handleAttempts {
		t.Errorf("failing message handled %d times, want %d", calls["bad"], handleAttempts)
	}
	if !slices.Equal(dlt.offsets, []int64{1}) || !errors.Is(dlt.causes[0], errCannotHandle) {
		t.Errorf(
			"dead-lettered offsets %v causes %v, want [1] with the handler's error",
			dlt.offsets,
			dlt.causes,
		)
	}
	if !slices.Equal(session.marked, []int64{1, 2}) {
		t.Errorf("marked offsets %v, want [1 2]", session.marked)
	}
}

func TestConsumeClaimDeadLettersAPanickingHandlerInsteadOfCrashing(t *testing.T) {
	t.Parallel()
	calls := map[string]int{}
	dlt := &spyDeadLetters{}
	h := groupHandler{log: logger.Nop(), router: handlerOn(calls), deadLetters: dlt}
	session := &fakeSession{ctx: context.Background()}

	if err := h.ConsumeClaim(session, claimOf("panic")); err != nil {
		t.Fatalf("ConsumeClaim returned error %v", err)
	}
	if !slices.Equal(dlt.offsets, []int64{1}) || !slices.Equal(session.marked, []int64{1}) {
		t.Errorf("dead-lettered %v marked %v, want [1] and [1]", dlt.offsets, session.marked)
	}
}

func TestConsumeClaimStopsWithoutMarkingWhenTheDeadLetterWriteFails(t *testing.T) {
	t.Parallel()
	down := errors.New("no broker")
	calls := map[string]int{}
	h := groupHandler{
		log:         logger.Nop(),
		router:      handlerOn(calls),
		deadLetters: &spyDeadLetters{err: down},
	}
	session := &fakeSession{ctx: context.Background()}

	err := h.ConsumeClaim(session, claimOf("ok", "bad", "ok"))
	if !errors.Is(err, down) {
		t.Errorf("ConsumeClaim returned %v, want the dead-letter error", err)
	}
	if !slices.Equal(session.marked, []int64{1}) {
		t.Errorf(
			"marked offsets %v, want [1]: the failed message and the ones after it are read again",
			session.marked,
		)
	}
	if calls["ok"] != 1 {
		t.Errorf(
			"message after the failed one handled %d times, want only the first one",
			calls["ok"],
		)
	}
}

func TestConsumeClaimStopsWithoutDeadLetteringWhenTheSessionEndsBetweenTries(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := map[string]int{}
	dlt := &spyDeadLetters{}
	h := groupHandler{
		log:         logger.Nop(),
		router:      handlerOn(calls),
		deadLetters: dlt,
		backoff:     time.Hour,
	}
	session := &fakeSession{ctx: ctx}

	if err := h.ConsumeClaim(session, claimOf("bad")); !errors.Is(err, context.Canceled) {
		t.Errorf("ConsumeClaim returned %v, want context.Canceled", err)
	}
	if calls["bad"] != 1 || len(dlt.offsets) != 0 || len(session.marked) != 0 {
		t.Errorf("handled %d times, dead-lettered %v, marked %v; want 1, none, none",
			calls["bad"], dlt.offsets, session.marked)
	}
}

func TestConsumeClaimHandsTheMessageHeadersToTheHandler(t *testing.T) {
	t.Parallel()
	msgs := make(chan *sarama.ConsumerMessage, 1)
	msgs <- &sarama.ConsumerMessage{
		Topic:   "t",
		Headers: []*sarama.RecordHeader{{Key: []byte("trace_id"), Value: []byte("up-1")}},
	}
	close(msgs)
	var trace string
	router := NewRouter()
	router.Handle("t", func(_ context.Context, _, _ []byte, headers map[string]string) error {
		trace = headers["trace_id"]
		return nil
	})
	h := groupHandler{log: logger.Nop(), router: router}

	if err := h.ConsumeClaim(
		&fakeSession{ctx: context.Background()},
		fakeClaim{msgs: msgs},
	); err != nil {
		t.Fatalf("ConsumeClaim returned error %v", err)
	}
	if trace != "up-1" {
		t.Errorf("handler got trace_id %q, want up-1", trace)
	}
}

// fakeGroup is a consumer group that fails to join with each of failures in
// turn, then joins and stays until ctx is done.
type fakeGroup struct {
	sarama.ConsumerGroup
	failures []error
	joins    atomic.Int32
	errors   chan error
}

func (g *fakeGroup) Consume(ctx context.Context, _ []string, _ sarama.ConsumerGroupHandler) error {
	if n := int(g.joins.Add(1)); n <= len(g.failures) {
		return g.failures[n-1]
	}
	<-ctx.Done()
	return nil
}

func (g *fakeGroup) Errors() <-chan error { return g.errors }

// consume runs Consume on a group that fails with failures. It must be called
// inside a synctest bubble; stop ends it and returns what it returned.
func consume(t *testing.T, failures ...error) (group *fakeGroup, stop func() error) {
	t.Helper()
	group = &fakeGroup{failures: failures, errors: make(chan error)}
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan error, 1)
	go func() {
		c := &KafkaConsumer{Log: logger.Nop(), Consumer: group}
		result <- c.Consume(ctx, handlerOn(map[string]int{}), &spyDeadLetters{})
	}()
	return group, func() error {
		cancel()
		close(group.errors)
		return <-result
	}
}

func TestConsumeWaitsAndJoinsAgainWhileTheBrokersAreDown(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		group, stop := consume(t, sarama.ErrOutOfBrokers, sarama.ErrOutOfBrokers)

		for want := int32(1); want <= 3; want++ {
			synctest.Wait()
			if got := group.joins.Load(); got != want {
				t.Errorf("joined %d times after %d waits, want %d", got, want-1, want)
			}
			time.Sleep(reconnectWait)
		}

		if err := stop(); err != nil {
			t.Errorf("Consume = %v, want nil: the outage was over", err)
		}
	})
}

func TestConsumeStopsAtOnceWhenAskedToWhileItWaits(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		_, stop := consume(t, sarama.ErrOutOfBrokers)
		synctest.Wait()
		start := time.Now()

		err := stop()

		if err != nil || time.Since(start) != 0 {
			t.Errorf("Consume = %v after %v, want nil at once", err, time.Since(start))
		}
	})
}

func TestConsumeWithNoTopicToReadWaitsUntilItIsToldToStop(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		group := &fakeGroup{errors: make(chan error)}
		defer close(group.errors)
		ctx, cancel := context.WithCancel(t.Context())
		result := make(chan error, 1)
		go func() {
			c := &KafkaConsumer{Log: logger.Nop(), Consumer: group}
			result <- c.Consume(ctx, NewRouter(), &spyDeadLetters{})
		}()

		synctest.Wait()
		if len(result) > 0 || group.joins.Load() > 0 {
			t.Errorf("ended: %t, joined its group %d times; want it to wait, without joining",
				len(result) > 0, group.joins.Load())
		}
		cancel()

		if err := <-result; err != nil {
			t.Errorf("Consume = %v, want nil", err)
		}
	})
}

func TestConsumeFailsWhenItsGroupIsClosed(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		_, stop := consume(t, sarama.ErrClosedConsumerGroup)
		synctest.Wait()

		if err := stop(); !errors.Is(err, sarama.ErrClosedConsumerGroup) {
			t.Errorf("Consume = %v, want %v", err, sarama.ErrClosedConsumerGroup)
		}
	})
}
