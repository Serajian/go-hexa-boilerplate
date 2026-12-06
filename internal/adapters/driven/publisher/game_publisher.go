package publisher

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

type GameAdapter struct {
	producer producer
}

func NewAdapter(p producer) *GameAdapter {
	return &GameAdapter{producer: p}
}

func (a *GameAdapter) ProduceTest(ctx context.Context, topic, key string, msg interface{}) error {
	return a.producer.Produce(ctx, topic, key, msg)
}

var _ game.DrivenPublisher = (*GameAdapter)(nil)
