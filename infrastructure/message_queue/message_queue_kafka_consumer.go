package message_queue

import (
	"context"
	"fmt"

	"boilerplate/config"
	"boilerplate/internal/ports"
	"boilerplate/pkg/apperror"
	"boilerplate/pkg/logger"

	"github.com/IBM/sarama"
)

type KafkaConsumerConfig struct {
	Name    string
	Address string
	Port    int
	GroupID string
	Topics  []string
}

type KafkaConsumerAdapter struct {
	Config   *KafkaConsumerConfig
	Consumer sarama.ConsumerGroup
}

func (c *KafkaConsumerAdapter) Connect(ctx context.Context) error {
	brokers := []string{fmt.Sprintf("%s:%d", c.Config.Address, c.Config.Port)}

	cfg := sarama.NewConfig()
	cfg.Version = sarama.V1_0_0_0
	cfg.Consumer.Return.Errors = true
	cfg.Consumer.Offsets.Initial = sarama.OffsetNewest

	consumer, err := sarama.NewConsumerGroup(brokers, c.Config.GroupID, cfg)
	if err != nil {
		return fmt.Errorf("%w: failed to consume message: %w", apperror.ErrUnavailable, err)
	}

	c.Consumer = consumer

	logger.GetLogger().Info(&logger.Log{
		Event:   "connect kafka consumer",
		TraceID: config.GetTraceID(ctx),
	})

	return nil
}

func (c *KafkaConsumerAdapter) Close() error {
	if c.Consumer != nil {
		return c.Consumer.Close()
	}
	return nil
}

func (c *KafkaConsumerAdapter) Consume(
	ctx context.Context,
	handler sarama.ConsumerGroupHandler,
) error {
	if c.Consumer != nil {
		return fmt.Errorf("%w: consumer group not connected", apperror.ErrUnavailable)
	}
	return c.Consumer.Consume(ctx, c.Config.Topics, handler)
}

var _ ports.MessageQueueConsumer = (*KafkaConsumerAdapter)(nil)
