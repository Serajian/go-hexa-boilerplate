package messaging

import (
	"context"
	"errors"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/IBM/sarama"
)

// spyProducer records the message it is asked to send.
type spyProducer struct {
	sarama.SyncProducer
	sent *sarama.ProducerMessage
}

func (p *spyProducer) SendMessage(msg *sarama.ProducerMessage) (int32, int64, error) {
	p.sent = msg
	return 0, 0, nil
}

func headerMap(headers []sarama.RecordHeader) map[string]string {
	m := make(map[string]string, len(headers))
	for _, h := range headers {
		m[string(h.Key)] = string(h.Value)
	}
	return m
}

func TestProduceSendsTheSourceInAHeader(t *testing.T) {
	t.Parallel()
	spy := &spyProducer{}
	p := &KafkaProducer{
		Log:      logger.Nop(),
		Config:   &KafkaProducerConfig{Source: "svc"},
		Producer: spy,
	}

	if err := p.Produce(context.Background(), "t", "", []byte("{}")); err != nil {
		t.Fatalf("Produce returned error %v", err)
	}
	if got := headerMap(spy.sent.Headers)[headerSource]; got != "svc" {
		t.Errorf("source header = %q, want svc", got)
	}
}

func TestDeadLetterCopiesTheMessageToItsDeadLetterTopicWithWhereAndWhyItFailed(t *testing.T) {
	t.Parallel()
	spy := &spyProducer{}
	p := &KafkaProducer{Log: logger.Nop(), Config: &KafkaProducerConfig{}, Producer: spy}
	msg := &sarama.ConsumerMessage{
		Topic: "game.created", Partition: 2, Offset: 41, Key: []byte("k"), Value: []byte("v"),
		Headers: []*sarama.RecordHeader{{Key: []byte("trace_id"), Value: []byte("up-1")}},
	}

	if err := p.DeadLetter(context.Background(), msg, errors.New("cannot handle")); err != nil {
		t.Fatalf("DeadLetter returned error %v", err)
	}
	sent := spy.sent
	if sent.Topic != "game.created.dlt" {
		t.Errorf("topic = %q, want game.created.dlt", sent.Topic)
	}
	key, _ := sent.Key.Encode()
	value, _ := sent.Value.Encode()
	if string(key) != "k" || string(value) != "v" {
		t.Errorf("key, value = %q, %q; want k, v", key, value)
	}
	want := map[string]string{
		"trace_id":         "up-1",
		headerDLTError:     "cannot handle",
		headerDLTTopic:     "game.created",
		headerDLTPartition: "2",
		headerDLTOffset:    "41",
	}
	got := headerMap(sent.Headers)
	for k, v := range want {
		if got[k] != v {
			t.Errorf("header %s = %q, want %q", k, got[k], v)
		}
	}
}

func TestDeadLetterLeavesTheKeyUnsetForAMessageWithoutOne(t *testing.T) {
	t.Parallel()
	spy := &spyProducer{}
	p := &KafkaProducer{Log: logger.Nop(), Config: &KafkaProducerConfig{}, Producer: spy}

	if err := p.DeadLetter(
		context.Background(),
		&sarama.ConsumerMessage{Topic: "t"},
		errors.New("x"),
	); err != nil {
		t.Fatalf("DeadLetter returned error %v", err)
	}
	if spy.sent.Key != nil {
		t.Errorf("key = %v, want nil so the partitioner may pick any partition", spy.sent.Key)
	}
}
