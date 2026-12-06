package publisher

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/messaging"
)

// replayer is what BoilerplateDeadLetters needs from the message queue.
type replayer interface {
	ReplayDeadLetters(
		ctx context.Context,
		topics []string,
		again func(messaging.DeadLetter) bool,
	) error
}

// BoilerplateDeadLetters holds the messages the app failed to handle in the
// dead-letter topics of the topics it reads.
type BoilerplateDeadLetters struct {
	queue  replayer
	topics func() []string
}

// NewBoilerplateDeadLetters replays the dead letters of the topics topics
// returns. It is asked at every replay, because the handlers that decide which
// topics the app reads are registered after this adapter is built.
func NewBoilerplateDeadLetters(q replayer, topics func() []string) *BoilerplateDeadLetters {
	return &BoilerplateDeadLetters{queue: q, topics: topics}
}

func (d *BoilerplateDeadLetters) Replay(
	ctx context.Context,
	again func(boilerplate.DeadLetter) bool,
) error {
	err := d.queue.ReplayDeadLetters(ctx, d.topics(), func(m messaging.DeadLetter) bool {
		return again(boilerplate.DeadLetter(m))
	})
	if err != nil {
		return boilerplate.ErrDeadLetters.Wrap(err)
	}
	return nil
}

var _ boilerplate.DrivenDeadLetters = (*BoilerplateDeadLetters)(nil)
