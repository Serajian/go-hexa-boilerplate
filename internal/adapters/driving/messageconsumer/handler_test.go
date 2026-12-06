package messageconsumer

import (
	"testing"

	"github.com/IBM/sarama"
)

func TestTraceHeaderOfReturnsTheProducersHeader(t *testing.T) {
	t.Parallel()
	msg := &sarama.ConsumerMessage{Headers: []*sarama.RecordHeader{
		{Key: []byte("content-type"), Value: []byte("application/json")},
		{Key: []byte(traceHeader), Value: []byte("upstream-42")},
	}}

	if got := traceHeaderOf(msg); got != "upstream-42" {
		t.Errorf("traceHeaderOf = %q, want %q", got, "upstream-42")
	}
}

func TestTraceHeaderOfIsEmptyWithoutTheHeader(t *testing.T) {
	t.Parallel()
	if got := traceHeaderOf(&sarama.ConsumerMessage{}); got != "" {
		t.Errorf("traceHeaderOf = %q, want empty: the tracer makes a new id", got)
	}
}
