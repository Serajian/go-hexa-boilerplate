package publisher

import (
	"context"

	"boilerplate/infrastructure/registry"
	"boilerplate/internal/core/domain/game"
)

type GameAdapter struct {
	mq *registry.MessagingRegistry
}

func NewAdapter(mq *registry.MessagingRegistry) *GameAdapter {
	return &GameAdapter{mq: mq}
}

func (a *GameAdapter) ProduceTest(ctx context.Context, topic, key string, msg interface{}) error {
	return a.mq.GetKafkaProducer().Produce(ctx, topic, key, msg)
}

var _ game.Publisher = (*GameAdapter)(nil)
