// Package gameadmin holds the use cases behind game administration.
package gameadmin

import (
	"context"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
)

// gameService is what these use cases need from the game domain.
type gameService interface {
	Make(ctx context.Context, g *game.Entity) error
	GetByID(ctx context.Context, id int) (*game.Entity, error)
	EditByID(ctx context.Context, id int, changes game.Changes) (*game.Entity, error)
	RemoveByID(ctx context.Context, id int) error
	List(ctx context.Context, req page.Request) (page.Result[*game.Entity], error)
	ListAfter(ctx context.Context, req page.CursorRequest) (page.CursorResult[*game.Entity], error)
}

type UseCase struct {
	games gameService
}

func New(games gameService) *UseCase {
	return &UseCase{games: games}
}

// Game is a game as these use cases hand it out.
type Game struct {
	ID              int
	Name            string
	DefaultLeagueID int
	StartDate       time.Time
	EndDate         time.Time
	Status          string
}

func fromEntity(e *game.Entity) *Game {
	return &Game{
		ID:              e.ID,
		Name:            e.Name,
		DefaultLeagueID: e.DefaultLeagueID,
		StartDate:       e.StartDate,
		EndDate:         e.EndDate,
		Status:          string(e.Status),
	}
}
