package receiver

import (
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/Serajian/go-hexa-boilerplate/pkg/traceid"

	"github.com/IBM/sarama"
)

// ConsumerHandler for handling consume message
type ConsumerHandler struct{}

func NewConsumerHandler() *ConsumerHandler {
	return &ConsumerHandler{}
}

func (h *ConsumerHandler) Setup(sarama.ConsumerGroupSession) error {
	logger.Info("setup consumer")
	return nil
}

func (h *ConsumerHandler) Cleanup(sarama.ConsumerGroupSession) error {
	logger.Warn("cleanup consumer")
	return nil
}

func (h *ConsumerHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for msg := range claim.Messages() {
		traceID := traceid.Generate()
		ctx := traceid.Set(session.Context(), traceID)

		logger.From(ctx).
			Info("📩 consume claim", "topic", msg.Topic, "partition", msg.Partition, "offset", msg.Offset, "key", string(msg.Key))

		session.MarkMessage(msg, "done")
	}
	return nil
}
