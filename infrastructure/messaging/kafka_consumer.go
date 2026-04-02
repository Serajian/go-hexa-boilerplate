package messaging

import (
	"context"
	"fmt"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"

	"github.com/IBM/sarama"
)

// KafkaConsumerConfig holds the configuration for a Kafka consumer instance.
type KafkaConsumerConfig struct {
	Name    string   // Logical name of the consumer
	Address string   // Broker address (hostname or IP)
	Port    int      // Broker port
	GroupID string   // Kafka consumer group ID
	Topics  []string // List of topics to subscribe to
}

// KafkaConsumer implements the ports.MessageQueueConsumer interface
// using Sarama's ConsumerGroup.
type KafkaConsumer struct {
	Config   *KafkaConsumerConfig // Consumer configuration
	Consumer sarama.ConsumerGroup // Underlying Sarama consumer group
	Handler  sarama.ConsumerGroupHandler
}

// Connect initializes and connects to the Kafka consumer group with the given config.
func (c *KafkaConsumer) Connect(ctx context.Context) error {
	brokers := []string{fmt.Sprintf("%s:%d", c.Config.Address, c.Config.Port)}

	cfg := sarama.NewConfig()

	// 1. Kafka protocol version (must match the broker version)
	cfg.Version = sarama.V3_9_0_0

	// 2. Consumer behavior options
	cfg.Consumer.Return.Errors = true                            // Forward errors to the Errors() channel
	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest           // Start from oldest if no committed offset is found
	cfg.Consumer.Group.Rebalance.Retry.Max = 10                  // Retry rebalancing attempts up to 10 times
	cfg.Consumer.Group.Rebalance.Retry.Backoff = 2 * time.Second // Backoff duration between retries

	// 3. Offset commit settings
	cfg.Consumer.Offsets.AutoCommit.Enable = true              // Enable automatic offset commits
	cfg.Consumer.Offsets.AutoCommit.Interval = 1 * time.Second // Commit interval
	cfg.Consumer.Offsets.Retry.Max = 3                         // Retry commit if it fails

	// Create a new consumer group instance
	consumer, err := sarama.NewConsumerGroup(brokers, c.Config.GroupID, cfg)
	if err != nil {
		return errs.UnavailableErr("failed to connect to Kafka consumer").WithErr(err)
	}

	c.Consumer = consumer

	logger.From(ctx).Info("connected Kafka Consumer")

	return nil
}

// Consume starts consuming messages for the configured topics
// using the provided ConsumerGroupHandler.
func (c *KafkaConsumer) Consume(
	ctx context.Context,
) error {
	if c.Consumer == nil {
		return errs.UnavailableErr("Kafka group consumer not initialized")
	}

	for {
		if err := c.Consumer.Consume(ctx, c.Config.Topics, c.Handler); err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

// Close shuts down the consumer group connection gracefully.
func (c *KafkaConsumer) Close() error {
	if c.Consumer != nil {
		return c.Consumer.Close()
	}
	return nil
}

// Ensure KafkaConsumer implements the MessageQueueConsumer interface.
var _ infrastructure.MessageQueueConsumer = (*KafkaConsumer)(nil)
