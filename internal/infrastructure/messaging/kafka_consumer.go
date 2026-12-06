package messaging

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/IBM/sarama"
)

// KafkaConsumerConfig holds the configuration for a Kafka consumer instance.
type KafkaConsumerConfig struct {
	Name    string // Logical name of the consumer
	Address string // Broker address (hostname or IP)
	Port    int    // Broker port
	GroupID string // Kafka consumer group ID
}

// KafkaConsumer consumes topics with a Sarama consumer group.
type KafkaConsumer struct {
	Log      *logger.Logger
	Config   *KafkaConsumerConfig // Consumer configuration
	Consumer sarama.ConsumerGroup // Underlying Sarama consumer group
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
		return fmt.Errorf("failed to connect to Kafka consumer: %w", err)
	}

	c.Consumer = consumer

	c.Log.Info(ctx, "connected Kafka Consumer")

	return nil
}

// Consume reads the topics router routes, handing every message to it, until
// ctx is done, then returns nil; it returns an error only when consuming fails.
// A handler's ctx also ends when its partition is handed to another member.
func (c *KafkaConsumer) Consume(ctx context.Context, router *Router) error {
	if c.Consumer == nil {
		return errors.New("kafka group consumer not initialized")
	}

	h := groupHandler{log: c.Log, router: router}
	for {
		err := c.Consumer.Consume(ctx, router.Topics(), h)
		select {
		case <-ctx.Done():
			return nil // asked to stop: an error the stop caused is not a failure
		default:
		}
		if err != nil {
			return err
		}
	}
}

// groupHandler is the Sarama side of Consume: it hands each message of a claim
// to the router, then marks it.
type groupHandler struct {
	log    *logger.Logger
	router *Router
}

func (groupHandler) Setup(sarama.ConsumerGroupSession) error { return nil }

func (groupHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h groupHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for msg := range claim.Messages() {
		err := h.router.Dispatch(session.Context(), msg.Topic, msg.Key, msg.Value, headersOf(msg))
		if err != nil {
			// shortcut: a message that fails is logged and marked anyway, so it
			// is never tried again; add retries and a dead-letter topic when a
			// lost message matters.
			h.log.Error(session.Context(), "message not handled", "topic", msg.Topic,
				"partition", msg.Partition, "offset", msg.Offset, "error", err)
		}
		session.MarkMessage(msg, "")
	}
	return nil
}

// headersOf returns the headers of msg by key; a repeated key keeps its last
// value.
func headersOf(msg *sarama.ConsumerMessage) map[string]string {
	headers := make(map[string]string, len(msg.Headers))
	for _, hd := range msg.Headers {
		headers[string(hd.Key)] = string(hd.Value)
	}
	return headers
}

// Close shuts down the consumer group connection gracefully.
func (c *KafkaConsumer) Close() error {
	if c.Consumer != nil {
		return c.Consumer.Close()
	}
	return nil
}
