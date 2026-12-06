package gameadmin

import (
	"context"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

type CreateGameInput struct {
	Name            string
	DefaultLeagueID int
	StartDate       time.Time
	EndDate         time.Time
	Status          string
}

func (u *UseCase) CreateGame(ctx context.Context, in CreateGameInput) (*Game, error) {
	status, err := game.ParseStatus(in.Status)
	if err != nil {
		return nil, err
	}
	g := &game.Entity{
		Name:            in.Name,
		DefaultLeagueID: in.DefaultLeagueID,
		StartDate:       in.StartDate,
		EndDate:         in.EndDate,
		Status:          status,
	}
	if err = u.games.Make(ctx, g); err != nil {
		return nil, err
	}
	return fromEntity(g), nil
}
