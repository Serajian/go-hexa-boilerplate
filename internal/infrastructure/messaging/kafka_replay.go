package messaging

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/IBM/sarama"
)

// DeadLetter describes a message waiting in a dead-letter topic.
type DeadLetter struct {
	ID      string // where it waits: "<dead-letter topic>/<partition>/<offset>"
	Cause   string // the error it failed with
	Replays int    // how many times it was already replayed
}

// ReplayDeadLetters goes once through the messages that reached the dead-letter
// topics of topics since its last run, and sends each one again answers true
// for back to its topic; the others it passes over for good. A message that
// fails again comes back to the dead-letter topic as a new one, for the next
// run.
//
// Its place is committed under replayGroup, after the send: a crash in between
// sends a message twice, which consumers already allow. A replayed message
// lands after the ones sent since it first failed.
func (p *KafkaProducer) ReplayDeadLetters(
	ctx context.Context,
	topics []string,
	again func(DeadLetter) bool,
) (err error) {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_9_0_0
	cfg.Consumer.Return.Errors = true
	// A connection of its own: the producer's carries one request at a time, so
	// a read waiting on it would hold up every message the app publishes.
	brokers := []string{fmt.Sprintf("%s:%d", p.Config.Address, p.Config.Port)}
	client, err := sarama.NewClient(brokers, cfg)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer func() { err = errors.Join(err, client.Close()) }()

	consumer, err := sarama.NewConsumerFromClient(client)
	if err != nil {
		return fmt.Errorf("consumer: %w", err)
	}
	defer func() { err = errors.Join(err, consumer.Close()) }()

	existing, err := client.Topics()
	if err != nil {
		return fmt.Errorf("list topics: %w", err)
	}
	r := replay{client: client, consumer: consumer, send: p.send, again: again}
	var errs []error // one broken partition does not hold up the others
	for _, topic := range topics {
		dlt := topic + deadLetterSuffix
		if !slices.Contains(existing, dlt) {
			continue // nothing failed yet, and asking for its partitions would create it
		}
		partitions, err := client.Partitions(dlt)
		if err != nil {
			errs = append(errs, fmt.Errorf("partitions of %s: %w", dlt, err))
		}
		for _, partition := range partitions {
			if err := r.partition(ctx, topic, partition); err != nil {
				errs = append(errs, fmt.Errorf("replay %s/%d: %w", dlt, partition, err))
			}
		}
	}
	return errors.Join(errs...)
}

// replay is one run of ReplayDeadLetters.
type replay struct {
	client   sarama.Client
	consumer sarama.Consumer
	send     func(context.Context, *sarama.ProducerMessage) error
	again    func(DeadLetter) bool
}

// partition replays one partition of topic's dead-letter topic, from the place
// the last run reached up to the end it has now.
func (r replay) partition(ctx context.Context, topic string, partition int32) (err error) {
	dlt := topic + deadLetterSuffix
	oldest, err := r.client.GetOffset(dlt, partition, sarama.OffsetOldest)
	if err != nil {
		return err
	}
	end, err := r.client.GetOffset(dlt, partition, sarama.OffsetNewest)
	if err != nil {
		return err
	}
	offsets, err := sarama.NewOffsetManagerFromClient(replayGroup, r.client)
	if err != nil {
		return err
	}
	place, err := offsets.ManagePartition(dlt, partition)
	if err != nil {
		return errors.Join(err, offsets.Close())
	}
	defer func() {
		// Close commits the place reached and ends Errors, which tells whether
		// it could: an uncommitted place replays the same messages next time.
		err = errors.Join(err, offsets.Close())
		for e := range place.Errors() {
			err = errors.Join(err, e)
		}
	}()

	// Nothing committed yet, or what was left unread has expired: start at the
	// oldest message the partition still keeps.
	next, _ := place.NextOffset()
	next = max(next, oldest)
	if next >= end {
		return nil
	}
	pc, err := r.consumer.ConsumePartition(dlt, partition, next)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, pc.Close()) }()

	for next < end {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(replayIdle):
			return fmt.Errorf("no message at offset %d, want up to %d", next, end)
		case msg, ok := <-pc.Messages():
			if !ok { // it closes itself on an error, which Close returns
				return fmt.Errorf("stopped at offset %d, want up to %d", next, end)
			}
			if d := deadLetterOf(msg); r.again(d) {
				if err := r.send(ctx, replayOf(msg, topic, d.Replays+1)); err != nil {
					return err
				}
			}
			next = msg.Offset + 1
			place.MarkOffset(next, "") // a committed offset is the next one to read
		}
	}
	return nil
}

// deadLetterOf describes msg, read from a dead-letter topic.
func deadLetterOf(msg *sarama.ConsumerMessage) DeadLetter {
	headers := headersOf(msg)
	replays, _ := strconv.Atoi(headers[headerDLTReplays]) // absent, so 0, before the first replay
	return DeadLetter{
		ID:      fmt.Sprintf("%s/%d/%d", msg.Topic, msg.Partition, msg.Offset),
		Cause:   headers[headerDLTError],
		Replays: replays,
	}
}

// replayOf is msg as it was first sent to topic, without the headers its
// failure added, marked as replayed replays times. When it fails again
// DeadLetter keeps the mark, as it keeps every header.
func replayOf(msg *sarama.ConsumerMessage, topic string, replays int) *sarama.ProducerMessage {
	headers := make([]sarama.RecordHeader, 0, len(msg.Headers)+1)
	for _, h := range msg.Headers {
		if !strings.HasPrefix(string(h.Key), headerDLTPrefix) {
			headers = append(headers, *h)
		}
	}
	headers = append(headers, sarama.RecordHeader{
		Key:   []byte(headerDLTReplays),
		Value: []byte(strconv.Itoa(replays)),
	})
	return forward(msg, topic, headers)
}
