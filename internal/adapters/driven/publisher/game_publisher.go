package publisher

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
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

var _ game.DrivenPublisher = (*GameAdapter)(nil)
