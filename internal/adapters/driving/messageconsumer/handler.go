package messageconsumer

import (
	"github.com/IBM/sarama"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/traceid"
)

// Handler turns consumed messages into use case calls.
type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Setup(session sarama.ConsumerGroupSession) error {
	logger.From(session.Context()).Info("setup consumer")
	return nil
}

func (h *Handler) Cleanup(session sarama.ConsumerGroupSession) error {
	logger.From(session.Context()).Warn("cleanup consumer")
	return nil
}

func (h *Handler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for msg := range claim.Messages() {
		ctx := traceid.Set(session.Context(), traceIDOf(msg))

		logger.From(ctx).
			Info("📩 consume claim", "topic", msg.Topic, "partition", msg.Partition, "offset", msg.Offset, "key", string(msg.Key))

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
