package registry

import (
	"context"
	"fmt"

	"boilerplate/config"
	"boilerplate/infrastructure/message_queue"
	"boilerplate/internal/ports"

	"github.com/IBM/sarama"
)

type MQRegistry struct {
	producers map[string]ports.MessageQueueProducer
	consumers map[string]ports.MessageQueueConsumer
	traceID   string
}

func NewMQRegistry(ctx context.Context, handler sarama.ConsumerGroupHandler) (*MQRegistry, error) {
	mqRegistry := &MQRegistry{
		producers: make(map[string]ports.MessageQueueProducer),
		consumers: make(map[string]ports.MessageQueueConsumer),
		traceID:   config.GetTraceID(ctx),
	}

	for _, mqCFG := range config.Get().MQConfig {
		switch mqCFG.Type {
		case "producer":
			producer := &message_queue.KafkaProducerAdapter{
				Config: &message_queue.KafkaProducerConfig{
					Name:    mqCFG.Name,
					Port:    mqCFG.Port,
					Address: mqCFG.Address,
				},
			}
			if err := producer.Connect(ctx); err != nil {
				return nil, err
			}
			mqRegistry.producers[mqCFG.Name] = producer
		case "consumer":
			consumer := &message_queue.KafkaConsumerAdapter{
				Config: &message_queue.KafkaConsumerConfig{
					Name:    mqCFG.Name,
					Port:    mqCFG.Port,
					Address: mqCFG.Address,
					GroupID: mqCFG.GroupID,
					Topics:  mqCFG.Topics,
				},
				Handler: handler,
			}
			if err := consumer.Connect(ctx); err != nil {
				return nil, err
			}
			mqRegistry.consumers[mqCFG.Name] = consumer
		default:
			return nil, fmt.Errorf(`unknown MQ configuration "%s"`, mqCFG.Name)
		}
	}

	return mqRegistry, nil
}

func (r *MQRegistry) GetKafkaProducer() *message_queue.KafkaProducerAdapter {
	return r.producers["kafka-producer"].(*message_queue.KafkaProducerAdapter)
}

func (r *MQRegistry) GetKafkaConsumer() *message_queue.KafkaConsumerAdapter {
	return r.consumers["kafka-consumer"].(*message_queue.KafkaConsumerAdapter)
}

func (r *MQRegistry) Close() error {
	for _, p := range r.producers {
		if err := p.Close(); err != nil {
			return err
		}
	}
	for _, c := range r.consumers {
		if err := c.Close(); err != nil {
			return err
		}
	}
	return nil
}
