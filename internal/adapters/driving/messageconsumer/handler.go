package messageconsumer

import (
	"github.com/IBM/sarama"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

// Handler turns consumed messages into use case calls.
type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *Handler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *Handler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for msg := range claim.Messages() {
		_ = traceid.Set(session.Context(), traceIDOf(msg)) // the ctx a use case call will get
		session.MarkMessage(msg, "done")
	}
	return nil
}

// traceIDOf continues the producer's trace when the message carries one.
func traceIDOf(msg *sarama.ConsumerMessage) string {
	for _, h := range msg.Headers {
		if string(h.Key) == traceid.KafkaHeader {
			return traceid.FromHeader(string(h.Value))
		}
	}
	return traceid.Generate()
}
