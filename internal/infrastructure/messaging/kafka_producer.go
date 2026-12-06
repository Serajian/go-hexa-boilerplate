package messaging

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"

	"github.com/IBM/sarama"
)

// KafkaProducerConfig holds configuration settings for the Kafka producer.
type KafkaProducerConfig struct {
	Name    string // Logical name of the producer
	Port    int    // Kafka broker port
	Address string // Kafka broker host or IP
	Source  string // the service name, sent in the "source" header
}

// KafkaProducer sends messages to Kafka with Sarama's SyncProducer.
type KafkaProducer struct {
	Log      *logger.Logger
	Config   *KafkaProducerConfig // Producer configuration
	Producer sarama.SyncProducer  // Sarama synchronous producer instance
	client   sarama.Client        // the producer's connection; Ping asks it for metadata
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
	// Wait for every in-sync replica. That is only as safe as the topic's
	// min.insync.replicas: with the default of 1 it is no safer than one ack.
	// Run production topics with replication factor 3 and min.insync.replicas=2.
	cfg.Producer.RequiredAcks = sarama.WaitForAll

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

	client, err := sarama.NewClient(brokers, cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka producer: %w", err)
	}
	producer, err := sarama.NewSyncProducerFromClient(client)
	if err != nil {
		return errors.Join(fmt.Errorf("failed to create Kafka producer: %w", err), client.Close())
	}
	p.client, p.Producer = client, producer

	p.Log.Info(ctx, "connected Kafka producer")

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
	msg any,
) error {
	message := &sarama.ProducerMessage{
		Topic: topic,
		Value: buildValueEncoder(msg), // Encode message as bytes
		Headers: []sarama.RecordHeader{
			{Key: []byte(traceid.KafkaHeader), Value: []byte(traceid.Get(ctx))},
			{Key: []byte(headerContentType), Value: []byte("application/json")},
			{Key: []byte(headerSource), Value: []byte(p.Config.Source)},
		},
		Partition: -1,
	}
	if key != "" {
		message.Key = sarama.StringEncoder(key)
	}
	return p.send(ctx, message)
}

// DeadLetter copies msg, which the app failed to handle, to its topic's
// dead-letter topic with its key, value and headers, and adds why and where it
// failed, so it can be inspected and replayed.
func (p *KafkaProducer) DeadLetter(
	ctx context.Context,
	msg *sarama.ConsumerMessage,
	cause error,
) error {
	headers := make([]sarama.RecordHeader, 0, len(msg.Headers)+4)
	for _, h := range msg.Headers {
		headers = append(headers, *h)
	}
	headers = append(
		headers,
		sarama.RecordHeader{Key: []byte(headerDLTError), Value: []byte(cause.Error())},
		sarama.RecordHeader{Key: []byte(headerDLTTopic), Value: []byte(msg.Topic)},
		sarama.RecordHeader{
			Key:   []byte(headerDLTPartition),
			Value: []byte(strconv.Itoa(int(msg.Partition))),
		},
		sarama.RecordHeader{
			Key:   []byte(headerDLTOffset),
			Value: []byte(strconv.FormatInt(msg.Offset, 10)),
		},
	)
	return p.send(ctx, forward(msg, msg.Topic+deadLetterSuffix, headers))
}

// forward is msg's key and value, sent again to topic with headers.
func forward(
	msg *sarama.ConsumerMessage,
	topic string,
	headers []sarama.RecordHeader,
) *sarama.ProducerMessage {
	message := &sarama.ProducerMessage{
		Topic:     topic,
		Value:     sarama.ByteEncoder(msg.Value),
		Headers:   headers,
		Partition: -1,
	}
	if len(msg.Key) > 0 { // a nil key keeps the partitioner free to pick any partition
		message.Key = sarama.ByteEncoder(msg.Key)
	}
	return message
}

// send writes message and waits for the brokers to store it.
func (p *KafkaProducer) send(ctx context.Context, message *sarama.ProducerMessage) error {
	if _, _, err := p.Producer.SendMessage(message); err != nil {
		p.Log.Error(ctx, "failed produce message", "topic", message.Topic, "err", err)
		return fmt.Errorf("failed to produce message: %w", err)
	}
	return nil
}

// Ping asks the brokers for the cluster metadata, the first thing every client
// does on connect, so it shows a broker is reachable without writing anything.
// shortcut: sarama takes no context here, so ctx cannot cut the request short;
// its own Net/Metadata timeouts bound it.
func (p *KafkaProducer) Ping(_ context.Context) error {
	return p.client.RefreshMetadata()
}

// Close gracefully shuts down the Kafka producer connection. A producer made
// from a client does not close it, so the client is closed after it.
func (p *KafkaProducer) Close() error {
	var err error
	if p.Producer != nil {
		err = p.Producer.Close()
	}
	if p.client != nil {
		err = errors.Join(err, p.client.Close())
	}
	return err
}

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
