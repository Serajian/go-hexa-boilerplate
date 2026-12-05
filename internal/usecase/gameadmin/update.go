package gameadmin

import (
	"context"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

// UpdateGameInput changes only the fields that are not nil.
type UpdateGameInput struct {
	ID              int
	Name            *string
	DefaultLeagueID *int
	StartDate       *time.Time
	EndDate         *time.Time
	Status          *string
}

func (u *UseCase) UpdateGame(ctx context.Context, in UpdateGameInput) (*Game, error) {
	changes := game.Changes{
		Name:            in.Name,
		DefaultLeagueID: in.DefaultLeagueID,
		StartDate:       in.StartDate,
		EndDate:         in.EndDate,
	}
	if in.Status != nil {
		status, err := game.ParseStatus(*in.Status)
		if err != nil {
			return nil, err
		}
		changes.Status = &status
	}

	g, err := u.games.EditByID(ctx, in.ID, changes)
	if err != nil {
		return nil, err
	}
	return fromEntity(g), nil
}
