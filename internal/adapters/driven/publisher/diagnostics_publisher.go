package publisher

import (
	"context"
	"encoding/json"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/diagnostics"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/model"
	"github.com/Serajian/go-hexa-boilerplate/pkg/traceid"
)

type HcAdapter struct {
	producer infrastructure.MessageQueueProducer
}

func NewHcAdapter(p infrastructure.MessageQueueProducer) *HcAdapter {
	return &HcAdapter{
		producer: p,
	}
}

func (p *HcAdapter) Name() string { return "MESSAGING" }

func (p *HcAdapter) Check(ctx context.Context) error {
	msg := map[string]interface{}{"hc": "check Kafka producer health"}
	jsonMSG, _ := json.Marshal(msg)

	hcTopic := model.HCTopic
	return p.producer.Produce(ctx, hcTopic.String(), traceid.Get(ctx), jsonMSG)
}

var _ diagnostics.DrivenRepository = (*HcAdapter)(nil)
