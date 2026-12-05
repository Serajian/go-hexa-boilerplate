package registry

import (
	"context"
	"errors"
	"fmt"

	"github.com/IBM/sarama"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/messaging"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
)

type MessagingRegistry struct {
	publisher map[string]*messaging.KafkaProducer
	receiver  map[string]*messaging.KafkaConsumer
}

func NewMessagingRegistry(
	ctx context.Context,
	handler sarama.ConsumerGroupHandler,
) (*MessagingRegistry, error) {
	mqRegistry := &MessagingRegistry{
		publisher: make(map[string]*messaging.KafkaProducer),
		receiver:  make(map[string]*messaging.KafkaConsumer),
	}

	for _, mqCFG := range config.MQ() {
		switch mqCFG.Type() {
		case "producer":
			producer := &messaging.KafkaProducer{
				Config: &messaging.KafkaProducerConfig{
					Name:    mqCFG.Name(),
					Port:    mqCFG.Port(),
					Address: mqCFG.Address(),
				},
			}
			if err := producer.Connect(ctx); err != nil {
				return nil, err
			}
			mqRegistry.publisher[mqCFG.Name()] = producer
			logger.From(ctx).Info("producer registered")
		case "consumer":
			consumer := &messaging.KafkaConsumer{
				Config: &messaging.KafkaConsumerConfig{
					Name:    mqCFG.Name(),
					Port:    mqCFG.Port(),
					Address: mqCFG.Address(),
					GroupID: mqCFG.GroupID(),
					Topics:  mqCFG.Topics(),
				},
				Handler: handler,
			}
			if err := consumer.Connect(ctx); err != nil {
				return nil, err
			}
			mqRegistry.receiver[mqCFG.Name()] = consumer
			logger.From(ctx).Info("consumer registered")
		default:
			return nil, fmt.Errorf(`unknown MQ configuration "%s"`, mqCFG.Name())
		}
	}

	logger.From(ctx).Info("MQ initialized")

	return mqRegistry, nil
}

func (r *MessagingRegistry) GetKafkaProducer() *messaging.KafkaProducer {
	kafka, err := r.getPublisher("kafka-producer")
	if err != nil {
		logger.From(context.Background()).Fatal("get Kafka producer", "err", err)
	}
	return kafka
}

func (r *MessagingRegistry) GetKafkaConsumer() *messaging.KafkaConsumer {
	kafka, err := r.getReceiver("kafka-consumer")
	if err != nil {
		logger.From(context.Background()).Fatal("get Kafka consumer", "err", err)
	}
	return kafka
}

func (r *MessagingRegistry) Close() error {
	for _, p := range r.publisher {
		if err := p.Close(); err != nil {
			return err
		}
	}
	for _, c := range r.receiver {
		if err := c.Close(); err != nil {
			return err
		}
	}
	return nil
}

func (r *MessagingRegistry) getPublisher(name string) (*messaging.KafkaProducer, error) {
	producer, exists := r.publisher[name]
	if !exists {
		return nil, errors.New("no protocol found by this name: " + name)
	}
	return producer, nil
}

func (r *MessagingRegistry) getReceiver(name string) (*messaging.KafkaConsumer, error) {
	consumer, exists := r.receiver[name]
	if !exists {
		return nil, errors.New("no consumer found by this name: " + name)
	}
	return consumer, nil
}
