package publisher

import (
	"context"
	"encoding/json"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
)

// healthCheckTopic must exist in the broker; config/cfg_mq.go lists it among the default topics.
const healthCheckTopic = "HC"

type BoilerplateAdapter struct {
	producer infrastructure.MessageQueueProducer
}

func NewBoilerplateAdapter(p infrastructure.MessageQueueProducer) *BoilerplateAdapter {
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
