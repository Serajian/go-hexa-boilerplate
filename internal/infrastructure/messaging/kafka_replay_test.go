package messaging

import (
	"errors"
	"maps"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/IBM/sarama"
)

func TestReplayOfSendsTheMessageAsItWasFirstSentMarkedWithItsReplays(t *testing.T) {
	t.Parallel()
	msg := &sarama.ConsumerMessage{
		Topic: "t.dlt", Key: []byte("k"), Value: []byte("v"),
		Headers: []*sarama.RecordHeader{
			{Key: []byte("trace_id"), Value: []byte("up-1")},
			{Key: []byte(headerDLTError), Value: []byte("cannot handle")},
			{Key: []byte(headerDLTOffset), Value: []byte("41")},
			{Key: []byte(headerDLTReplays), Value: []byte("1")},
		},
	}

	got := replayOf(msg, "t", 2)

	key, _ := got.Key.Encode()
	value, _ := got.Value.Encode()
	if got.Topic != "t" || string(key) != "k" || string(value) != "v" {
		t.Errorf("topic, key, value = %q, %q, %q; want t, k, v", got.Topic, key, value)
	}
	want := map[string]string{"trace_id": "up-1", headerDLTReplays: "2"}
	if headers := headerMap(got.Headers); !maps.Equal(headers, want) {
		t.Errorf("headers = %v, want %v", headers, want)
	}
}

func TestDeadLetterOfAMessageNeverReplayedCountsNoReplays(t *testing.T) {
	t.Parallel()
	msg := &sarama.ConsumerMessage{
		Topic: "t.dlt", Partition: 2, Offset: 41,
		Headers: []*sarama.RecordHeader{{Key: []byte(headerDLTError), Value: []byte("boom")}},
	}

	want := DeadLetter{ID: "t.dlt/2/41", Cause: "boom", Replays: 0}
	if got := deadLetterOf(msg); got != want {
		t.Errorf("deadLetterOf = %+v, want %+v", got, want)
	}
}

// The count is what ends the replays, so it must survive the round trip:
// replayed, failed again, read back from the dead-letter topic.
func TestAReplayedMessageThatFailsAgainKeepsItsReplays(t *testing.T) {
	t.Parallel()
	replayed := replayOf(&sarama.ConsumerMessage{Topic: "t.dlt", Value: []byte("v")}, "t", 2)
	read := &sarama.ConsumerMessage{Topic: "t"}
	for _, h := range replayed.Headers {
		read.Headers = append(read.Headers, &h)
	}
	spy := &spyProducer{}
	p := &KafkaProducer{Log: logger.Nop(), Config: &KafkaProducerConfig{}, Producer: spy}

	if err := p.DeadLetter(t.Context(), read, errors.New("boom")); err != nil {
		t.Fatalf("DeadLetter returned error %v", err)
	}

	again := &sarama.ConsumerMessage{Topic: spy.sent.Topic}
	for _, h := range spy.sent.Headers {
		again.Headers = append(again.Headers, &h)
	}
	if got := deadLetterOf(again); got.Replays != 2 || got.Cause != "boom" {
		t.Errorf("deadLetterOf = %+v, want 2 replays and the new cause", got)
	}
}
