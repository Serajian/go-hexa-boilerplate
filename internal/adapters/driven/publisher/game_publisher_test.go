package publisher

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

// spyProducer records what it is asked to produce and answers with err.
type spyProducer struct {
	topic, key string
	msg        any
	err        error
}

func (s *spyProducer) Produce(_ context.Context, topic, key string, msg any) error {
	s.topic, s.key, s.msg = topic, key, msg
	return s.err
}

func TestGameCreatedPublishesTheWholeGameKeyedByItsID(t *testing.T) {
	t.Parallel()
	spy := &spyProducer{}
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	g := &game.Entity{
		ID: 42, Name: "cup", DefaultLeagueID: 7, StartDate: start,
		EndDate: start.AddDate(0, 1, 0), Status: game.ActiveGame,
	}

	if err := NewGamePublisher(
		spy,
		GameTopics{Created: "games.created"},
	).GameCreated(context.Background(), g); err != nil {
		t.Fatalf("GameCreated returned error %v", err)
	}

	if spy.topic != "games.created" || spy.key != "42" {
		t.Errorf("produced to topic %q with key %q, want the configured topic and \"42\"",
			spy.topic, spy.key)
	}
	body, ok := spy.msg.([]byte)
	if !ok {
		t.Fatalf("produced a %T, want the JSON bytes", spy.msg)
	}
	var got gameCreatedEvent
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("message is not JSON: %v", err)
	}
	want := gameCreatedEvent{
		ID: 42, Name: "cup", DefaultLeagueID: 7, StartDate: start,
		EndDate: start.AddDate(0, 1, 0), Status: "ACTIVE",
	}
	if got != want {
		t.Errorf("event = %+v, want %+v", got, want)
	}
}

func TestGameCreatedReportsAFailedProduceAsInternal(t *testing.T) {
	t.Parallel()
	spy := &spyProducer{err: errors.New("broker down")}

	err := NewGamePublisher(
		spy,
		GameTopics{Created: "games.created"},
	).GameCreated(context.Background(), &game.Entity{ID: 1})

	if !errors.Is(err, game.ErrInternal) {
		t.Errorf("GameCreated error = %v, want %v", err, game.ErrInternal)
	}
}
