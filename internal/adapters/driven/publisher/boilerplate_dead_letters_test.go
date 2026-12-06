package publisher

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/messaging"
)

// spyQueue offers one dead letter, records the topics it is asked about and
// returns err.
type spyQueue struct {
	topics []string
	err    error
}

func (q *spyQueue) ReplayDeadLetters(
	_ context.Context,
	topics []string,
	again func(messaging.DeadLetter) bool,
) error {
	q.topics = topics
	again(messaging.DeadLetter{ID: "t.dlt/0/1", Cause: "boom", Replays: 2})
	return q.err
}

func TestReplayOffersTheDeadLettersOfTheTopicsTheAppReads(t *testing.T) {
	t.Parallel()
	q := &spyQueue{}
	d := NewBoilerplateDeadLetters(q, func() []string { return []string{"t"} })

	var got boilerplate.DeadLetter
	err := d.Replay(context.Background(), func(l boilerplate.DeadLetter) bool {
		got = l
		return true
	})
	if err != nil {
		t.Fatalf("Replay = %v, want nil", err)
	}
	if !slices.Equal(q.topics, []string{"t"}) {
		t.Errorf("asked about topics %v, want [t]", q.topics)
	}
	if want := (boilerplate.DeadLetter{ID: "t.dlt/0/1", Cause: "boom", Replays: 2}); got != want {
		t.Errorf("offered %+v, want %+v", got, want)
	}
}

func TestReplayWrapsTheQueueErrorOntoTheDomainOne(t *testing.T) {
	t.Parallel()
	down := errors.New("no broker")
	d := NewBoilerplateDeadLetters(&spyQueue{err: down}, func() []string { return nil })

	err := d.Replay(context.Background(), func(boilerplate.DeadLetter) bool { return false })
	if !errors.Is(err, boilerplate.ErrDeadLetters) || !errors.Is(err, down) {
		t.Errorf("Replay = %v, want %v caused by %v", err, boilerplate.ErrDeadLetters, down)
	}
}
