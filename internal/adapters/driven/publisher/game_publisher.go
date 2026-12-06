// Package publisher implements the domains' DrivenEventPublisher ports on top
// of the message queue.
package publisher

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

// GameTopics names the topic of each game event. It mirrors
// config.GameTopicsConfig field for field (an adapter does not import config),
// so bootstrap converts one into the other; a new event adds its field to
// both, never a constructor argument.
type GameTopics struct {
	Created string
}

type GamePublisher struct {
	producer producer
	topics   GameTopics
}

// NewGamePublisher writes each event to the topic topics names for it. The
// messages are described in docs/asyncapi.yaml; the event structs below must
// match it.
func NewGamePublisher(p producer, topics GameTopics) *GamePublisher {
	return &GamePublisher{producer: p, topics: topics}
}

// gameCreatedEvent is the GameCreated message of docs/asyncapi.yaml: the whole
// game (a fact event), so a consumer needs no call back to read it. Fields are
// only ever added, never renamed, so old consumers keep working.
type gameCreatedEvent struct {
	ID              int       `json:"id"`
	Name            string    `json:"name"`
	DefaultLeagueID int       `json:"default_league_id"`
	StartDate       time.Time `json:"start_date"`
	EndDate         time.Time `json:"end_date"`
	Status          string    `json:"status"`
}

// GameCreated publishes the game keyed by its id, so every event of one game
// lands on one partition, in order.
func (p *GamePublisher) GameCreated(ctx context.Context, g *game.Entity) error {
	body, err := json.Marshal(gameCreatedEvent{
		ID:              g.ID,
		Name:            g.Name,
		DefaultLeagueID: g.DefaultLeagueID,
		StartDate:       g.StartDate,
		EndDate:         g.EndDate,
		Status:          string(g.Status),
	})
	if err != nil {
		return game.ErrInternal.Wrap(err)
	}
	if err := p.producer.Produce(ctx, p.topics.Created, strconv.Itoa(g.ID), body); err != nil {
		return game.ErrInternal.Wrap(err)
	}
	return nil
}

var _ game.DrivenEventPublisher = (*GamePublisher)(nil)
