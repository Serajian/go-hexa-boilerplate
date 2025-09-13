package message_queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"boilerplate/config"
	"boilerplate/internal/ports"
	"boilerplate/pkg/apperror"
	"boilerplate/pkg/logger"

	"github.com/IBM/sarama"
)

type KafkaProducerConfig struct {
	Name    string
	Port    int
	Address string
}
type KafkaProducerAdapter struct {
	Config   *KafkaProducerConfig
	Producer sarama.SyncProducer
}

func (p *KafkaProducerAdapter) Connect(ctx context.Context) error {
	// kafka config
	brokers := []string{fmt.Sprintf("%s:%d", p.Config.Address, p.Config.Port)}

	cfg := sarama.NewConfig()
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Partitioner = sarama.NewRoundRobinPartitioner
	cfg.Producer.Return.Successes = true
	cfg.Producer.Return.Errors = true

	// producer config
	producer, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return fmt.Errorf(
			"%w: failed to connect to Kafka Producer: %w",
			apperror.ErrUnavailable,
			err,
		)
	}

	p.Producer = producer

	logger.GetLogger().Info(&logger.Log{
		Event:   "connect kafka producer",
		TraceID: config.GetTraceID(ctx),
	})

	return nil
}

func (p *KafkaProducerAdapter) Produce(topic string, msg json.RawMessage) error {
	message := &sarama.ProducerMessage{
		Topic:     topic,
		Key:       nil,
		Value:     sarama.ByteEncoder(msg),
		Headers:   nil,
		Metadata:  nil,
		Offset:    0,
		Partition: 0,
		Timestamp: time.Time{},
	}

	partition, offset, err := p.Producer.SendMessage(message)
	if err != nil {
		return fmt.Errorf(
			"%w: failed to produce message: %w, partiotion:%d, offset: %d",
			apperror.ErrUnavailable,
			err,
			partition,
			offset,
		)
	}
	return nil
}

func (p *KafkaProducerAdapter) Close() error {
	if p.Producer != nil {
		return p.Producer.Close()
	}
	return nil
}

var _ ports.MessageQueueProducer = (*KafkaProducerAdapter)(nil)
