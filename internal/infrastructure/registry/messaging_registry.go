package registry

import (
	"context"
	"errors"
	"fmt"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/messaging"
)

type MessagingRegistry struct {
	log       *logger.Logger
	publisher map[string]*messaging.KafkaProducer
	receiver  map[string]*messaging.KafkaConsumer
}

// NewMessagingRegistry connects every producer and consumer in cfgs; source is
// the service name the producers send with each message.
func NewMessagingRegistry(
	ctx context.Context,
	cfgs []config.MQConfig,
	source string,
	log *logger.Logger,
) (*MessagingRegistry, error) {
	mqRegistry := &MessagingRegistry{
		log:       log,
		publisher: make(map[string]*messaging.KafkaProducer),
		receiver:  make(map[string]*messaging.KafkaConsumer),
	}

	for _, mqCFG := range cfgs {
		kafka := messaging.KafkaConfig{
			Address:  mqCFG.Address(),
			Port:     mqCFG.Port(),
			Username: mqCFG.Username(),
			Password: mqCFG.Password(),
			SSL:      mqCFG.SSL(),
		}
		switch mqCFG.Type() {
		case "producer":
			producer := &messaging.KafkaProducer{
				Log: log,
				Config: &messaging.KafkaProducerConfig{
					KafkaConfig: kafka,
					Name:        mqCFG.Name(),
					Source:      source,
				},
			}
			if err := producer.Connect(ctx); err != nil {
				return nil, err
			}
			mqRegistry.publisher[mqCFG.Name()] = producer
			log.Info(ctx, "producer registered")
		case "consumer":
			consumer := &messaging.KafkaConsumer{
				Log: log,
				Config: &messaging.KafkaConsumerConfig{
					KafkaConfig: kafka,
					Name:        mqCFG.Name(),
					GroupID:     mqCFG.GroupID(),
				},
			}
			if err := consumer.Connect(ctx); err != nil {
				return nil, err
			}
			mqRegistry.receiver[mqCFG.Name()] = consumer
			log.Info(ctx, "consumer registered")
		default:
			return nil, fmt.Errorf(`unknown MQ configuration "%s"`, mqCFG.Name())
		}
	}

	log.Info(ctx, "MQ initialized")

	return mqRegistry, nil
}

// KafkaProducer returns the producer named in config. Call it while wiring.
func (r *MessagingRegistry) KafkaProducer() (*messaging.KafkaProducer, error) {
	return r.getPublisher("kafka-producer")
}

// KafkaConsumer returns the consumer named in config. Call it while wiring.
func (r *MessagingRegistry) KafkaConsumer() (*messaging.KafkaConsumer, error) {
	return r.getReceiver("kafka-consumer")
}

// Close closes every producer and consumer, even when one of them fails.
func (r *MessagingRegistry) Close() error {
	errs := make([]error, 0, len(r.publisher)+len(r.receiver))
	for _, p := range r.publisher {
		errs = append(errs, p.Close())
	}
	for _, c := range r.receiver {
		errs = append(errs, c.Close())
	}
	return errors.Join(errs...)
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
