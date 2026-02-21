package mq_driven

import (
	"context"
	"encoding/json"

	"boilerplate/internal/ports"
	"boilerplate/pkg/traceid"
)

type KafkaProducerHealth struct {
	producer ports.MessageQueueProducer
}

func NewKafkaProducerHealth(p ports.MessageQueueProducer) *KafkaProducerHealth {
	return &KafkaProducerHealth{
		producer: p,
	}
}

func (p *KafkaProducerHealth) Name() string { return "kafka_producer" }

func (p *KafkaProducerHealth) Check(ctx context.Context) error {
	msg := map[string]interface{}{"hc": "check kafka producer health"}
	jsonMSG, _ := json.Marshal(msg)

	return p.producer.Produce(ctx, "hc", traceid.Get(ctx), jsonMSG)
}

var _ ports.HealthChecker = (*KafkaProducerHealth)(nil)
