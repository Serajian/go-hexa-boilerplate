package messaging

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/IBM/sarama"
)

// fakeSession records the offsets it is asked to mark.
type fakeSession struct {
	sarama.ConsumerGroupSession
	marked []int64
}

func (s *fakeSession) Context() context.Context { return context.Background() }

func (s *fakeSession) MarkMessage(msg *sarama.ConsumerMessage, _ string) {
	s.marked = append(s.marked, msg.Offset)
}

// fakeClaim hands out the messages of its channel.
type fakeClaim struct {
	sarama.ConsumerGroupClaim
	msgs chan *sarama.ConsumerMessage
}

func (c fakeClaim) Messages() <-chan *sarama.ConsumerMessage { return c.msgs }

func TestConsumeClaimRoutesEveryMessageAndMarksItEvenWhenHandlingFails(t *testing.T) {
	t.Parallel()
	msgs := make(chan *sarama.ConsumerMessage, 2)
	msgs <- &sarama.ConsumerMessage{
		Topic: "t", Offset: 1, Value: []byte("bad"),
		Headers: []*sarama.RecordHeader{{Key: []byte("trace_id"), Value: []byte("up-1")}},
	}
	msgs <- &sarama.ConsumerMessage{Topic: "t", Offset: 2, Value: []byte("ok")}
	close(msgs)
	var traces []string
	router := NewRouter()
	router.Handle("t", func(_ context.Context, _, value []byte, headers map[string]string) error {
		traces = append(traces, headers["trace_id"])
		if string(value) == "bad" {
			return errors.New("cannot handle")
		}
		return nil
	})
	h := groupHandler{log: logger.Nop(), router: router}
	session := &fakeSession{}

	if err := h.ConsumeClaim(session, fakeClaim{msgs: msgs}); err != nil {
		t.Fatalf("ConsumeClaim returned error %v", err)
	}
	if !slices.Equal(traces, []string{"up-1", ""}) {
		t.Errorf("handled with trace headers %q, want [up-1 \"\"]", traces)
	}
	if !slices.Equal(session.marked, []int64{1, 2}) {
		t.Errorf("marked offsets %v, want [1 2]: a failed message is marked too", session.marked)
	}
}
