package messaging

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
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
	// Sarama commits only the offsets the handler marked, and the handler
	// marks a message once it is handled or dead-lettered, so an auto-commit
	// never skips a message still being handled.
	cfg.Consumer.Offsets.AutoCommit.Enable = true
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

// deadLetters takes the messages the app failed to handle; KafkaProducer is one.
type deadLetters interface {
	DeadLetter(ctx context.Context, msg *sarama.ConsumerMessage, cause error) error
}

// Consume reads the topics router routes, handing every message to it, until
// ctx is done, then returns nil. When consuming fails (the brokers are down) it
// waits and joins the group again; only a closed consumer is an error.
// A message whose handler keeps failing goes to dlt. A handler's ctx also ends
// when its partition is handed to another member.
func (c *KafkaConsumer) Consume(ctx context.Context, router *Router, dlt deadLetters) error {
	if c.Consumer == nil {
		return errors.New("kafka group consumer not initialized")
	}

	// Close closes Errors(), which ends this goroutine.
	go func() {
		for err := range c.Consumer.Errors() {
			c.Log.Error(ctx, "kafka consumer failed", "error", err)
		}
	}()

	h := groupHandler{log: c.Log, router: router, deadLetters: dlt, backoff: retryBackoff}
	for {
		err := c.Consumer.Consume(ctx, router.Topics(), h)
		select {
		case <-ctx.Done():
			return nil // asked to stop: an error the stop caused is not a failure
		default:
		}
		if errors.Is(err, sarama.ErrClosedConsumerGroup) {
			return err
		}
		if err == nil { // the group rebalanced
			continue
		}
		c.Log.Error(ctx, "kafka consumer disconnected, will join again",
			"wait", reconnectWait.String(), "error", err)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(reconnectWait):
		}
	}
}

// groupHandler is the Sarama side of Consume: it hands each message of a claim
// to the router and marks it once it is handled or dead-lettered. Its fields
// never change, so the claims of all partitions share it safely.
type groupHandler struct {
	log         *logger.Logger
	router      *Router
	deadLetters deadLetters
	backoff     time.Duration // wait before the second try; it doubles after each try
}

func (groupHandler) Setup(sarama.ConsumerGroupSession) error { return nil }

func (groupHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h groupHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for msg := range claim.Messages() {
		if err := h.handle(session.Context(), msg); err != nil {
			// msg stays unmarked: returning ends the session, and msg is read
			// again, by this member or another, once the group rejoins.
			return err
		}
		session.MarkMessage(msg, "")
	}
	return nil
}

// handle tries msg handleAttempts times; when every try fails it copies msg to
// the dead-letter topic. It returns an error only when msg must be read again:
// ctx ended between tries, or the dead-letter write failed.
func (h groupHandler) handle(ctx context.Context, msg *sarama.ConsumerMessage) error {
	wait := h.backoff
	for attempt := 1; ; attempt++ {
		err := h.dispatch(ctx, msg)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err() // it may have failed only because ctx ended: never dead-letter it
		}
		if attempt == handleAttempts {
			return h.deadLetter(ctx, msg, err)
		}
		h.log.Warn(ctx, "message not handled, retrying", "topic", msg.Topic,
			"partition", msg.Partition, "offset", msg.Offset, "attempt", attempt, "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
		wait *= 2
	}
}

// dispatch hands msg to the router. A handler that panics fails like one that
// returns an error, as in net/http, so one message cannot stop the app.
func (h groupHandler) dispatch(ctx context.Context, msg *sarama.ConsumerMessage) (err error) {
	defer func() {
		if p := recover(); p != nil {
			h.log.Error(ctx, "message handler panicked", "topic", msg.Topic,
				"panic", p, "stack", string(debug.Stack()))
			err = fmt.Errorf("handler panicked: %v", p)
		}
	}()
	return h.router.Dispatch(ctx, msg.Topic, msg.Key, msg.Value, headersOf(msg))
}

// deadLetter copies msg, which failed with cause, to the dead-letter topic.
func (h groupHandler) deadLetter(
	ctx context.Context,
	msg *sarama.ConsumerMessage,
	cause error,
) error {
	if err := h.deadLetters.DeadLetter(ctx, msg, cause); err != nil {
		return fmt.Errorf("dead-letter %s/%d/%d: %w", msg.Topic, msg.Partition, msg.Offset, err)
	}
	// every message here is one the app did not handle: alert on this line
	h.log.Error(ctx, "message sent to dead-letter topic", "topic", msg.Topic,
		"partition", msg.Partition, "offset", msg.Offset, "error", cause)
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
