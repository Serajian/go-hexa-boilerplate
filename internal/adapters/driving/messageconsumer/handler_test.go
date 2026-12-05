package messageconsumer

import (
	"testing"

	"github.com/IBM/sarama"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

func TestTraceIDOfTakesTheProducersHeader(t *testing.T) {
	t.Parallel()
	msg := &sarama.ConsumerMessage{Headers: []*sarama.RecordHeader{
		{Key: []byte("content-type"), Value: []byte("application/json")},
		{Key: []byte(traceid.KafkaHeader), Value: []byte("upstream-42")},
	}}

	if got := traceIDOf(msg); got != "upstream-42" {
		t.Errorf("traceIDOf = %q, want %q", got, "upstream-42")
	}
}

func TestTraceIDOfGeneratesOneWithoutTheHeader(t *testing.T) {
	t.Parallel()
	if got := traceIDOf(&sarama.ConsumerMessage{}); got == "" {
		t.Error("traceIDOf returned an empty id")
	}
}
