package messaging

import (
	"context"
	"fmt"
	"time"

	"github.com/IBM/sarama"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/traceid"
)

// KafkaProducerConfig holds configuration settings for the Kafka producer.
type KafkaProducerConfig struct {
	Name    string // Logical name of the producer
	Port    int    // Kafka broker port
	Address string // Kafka broker host or IP
}

// KafkaProducer implements ports.MessageQueueProducer using Sarama's SyncProducer.
type KafkaProducer struct {
	Config   *KafkaProducerConfig // Producer configuration
	Producer sarama.SyncProducer  // Sarama synchronous producer instance
}

// Connect initializes the Kafka producer with production-ready settings
// and establishes a connection to the given broker(s).
func (p *KafkaProducer) Connect(ctx context.Context) error {
	// Build broker address list from config
	brokers := []string{fmt.Sprintf("%s:%d", p.Config.Address, p.Config.Port)}

	cfg := sarama.NewConfig()

	// 1. Kafka protocol version (must match the broker version, e.g., 3.9.0 here)
	cfg.Version = sarama.V3_9_0_0

	// 2. Producer acknowledgment settings
	cfg.Producer.RequiredAcks = sarama.WaitForAll // Wait for all replicas to ack

	// 3. Partition strategy
	cfg.Producer.Partitioner = sarama.NewHashPartitioner // Distribute evenly across partitions by hash key

	// 4. Return behavior
	cfg.Producer.Return.Successes = true // Report successful sends
	cfg.Producer.Return.Errors = true    // Report failed sends

	// 5. Retry policy
	cfg.Producer.Retry.Max = 10                         // Retry up to 10 times
	cfg.Producer.Retry.Backoff = 100 * time.Millisecond // Delay between retries

	// 6. Timeout for waiting acknowledgments
	cfg.Producer.Timeout = 20 * time.Second

	// 7. Idempotent producer (ensures no duplicate messages on retries)
	cfg.Producer.Idempotent = true
	cfg.Net.MaxOpenRequests = 1 // Required for idempotent mode

	// 8. Compression to reduce bandwidth usage and improve throughput
	cfg.Producer.Compression = sarama.CompressionSnappy

	// Create a new SyncProducer with the above config
	producer, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka producer: %w", err)
	}

	// Assign the producer to the adapter
	p.Producer = producer

	logger.From(ctx).Info("connected Kafka producer")

	return nil
}

// Produce sends a single message to the specified Kafka topic. key is a
// business key: messages with the same key go to the same partition, in order;
// an empty key lets the partitioner pick any partition. The trace id travels in
// a header, never as the key.
func (p *KafkaProducer) Produce(
	ctx context.Context,
	topic string,
	key string,
	msg interface{},
) error {
	message := &sarama.ProducerMessage{
		Topic: topic,
		Value: buildValueEncoder(msg), // Encode message as bytes
		Headers: []sarama.RecordHeader{
			{
				Key:   []byte(traceid.KafkaHeader),
				Value: []byte(traceid.Get(ctx)),
			},
			{
				Key:   []byte("content-type"),
				Value: []byte("application/json"),
			},
		},
		Metadata: map[string]string{
			"source": config.App().Name,
		},
		Partition: -1,
	}
	if key != "" {
		message.Key = sarama.StringEncoder(key)
	}

	// Send the message synchronously and capture partition/offset
	partition, offset, err := p.Producer.SendMessage(message)
	if err != nil {
		logger.From(ctx).
			Error("failed produce message", "partition", partition, "offset", offset, "err", err, "topic", topic, "key", key)
		return fmt.Errorf("failed to produce message: %w", err)
	}

	return nil
}

// Close gracefully shuts down the Kafka producer connection.
func (p *KafkaProducer) Close() error {
	if p.Producer != nil {
		return p.Producer.Close()
	}
	return nil
}

// Ensure KafkaProducer implements the MessageQueueProducer interface.
var _ infrastructure.MessageQueueProducer = (*KafkaProducer)(nil)

// buildValueEncoder chooses the best Kafka encoder based on the type of input.
// - If input is []byte → use ByteEncoder (efficient for JSON/raw data).
// - If input is string → use StringEncoder (efficient for plain text).
// - Otherwise → fallback: convert to string and use StringEncoder.
func buildValueEncoder(value interface{}) sarama.Encoder {
	switch v := value.(type) {
	case []byte:
		return sarama.ByteEncoder(v)
	case string:
		return sarama.StringEncoder(v)
	default:
		return sarama.StringEncoder(fmt.Sprintf("%v", v))
	}
}
