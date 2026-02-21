package mq_driven

import (
	"context"

	"boilerplate/infrastructure/registry"
	"boilerplate/internal/ports"
)

type KafkaProducer struct {
	mq *registry.MQRegistry
}

func NewKafkaProducer(mq *registry.MQRegistry) *KafkaProducer {
	return &KafkaProducer{mq: mq}
}

func (p *KafkaProducer) Produce(ctx context.Context, topic, key string, msg interface{}) error {
	return p.mq.GetKafkaProducer().Produce(ctx, topic, key, msg)
}

var _ ports.Producer = (*KafkaProducer)(nil)
