package publisher

import (
	"context"
	"encoding/json"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
)

// healthCheckTopic must exist in the broker; config/cfg_mq.go lists it among the default topics.
const healthCheckTopic = "HC"

// producer is what the adapter needs from the message queue.
type producer interface {
	Produce(ctx context.Context, topic, key string, msg any) error
}

type BoilerplateAdapter struct {
	producer producer
}

func NewBoilerplateAdapter(p producer) *BoilerplateAdapter {
	return &BoilerplateAdapter{
		producer: p,
	}
}

func (p *BoilerplateAdapter) Name() string { return "MESSAGING" }

func (p *BoilerplateAdapter) Check(ctx context.Context) error {
	msg := map[string]interface{}{"hc": "check Kafka producer health"}
	jsonMSG, _ := json.Marshal(msg)

	return p.producer.Produce(ctx, healthCheckTopic, "", jsonMSG)
}

var _ boilerplate.DrivenPublisher = (*BoilerplateAdapter)(nil)
