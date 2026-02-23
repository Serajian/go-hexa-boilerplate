package messaging

import (
	"context"

	"boilerplate/infrastructure/registry"
)

type Adapter struct {
	mq *registry.MQRegistry
}

func NewAdapter(mq *registry.MQRegistry) *Adapter {
	return &Adapter{mq: mq}
}

func (a *Adapter) Produce(ctx context.Context, topic, key string, msg interface{}) error {
	return a.mq.GetKafkaProducer().Produce(ctx, topic, key, msg)
}
