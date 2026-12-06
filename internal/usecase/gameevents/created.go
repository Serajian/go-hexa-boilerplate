package gameevents

import (
	"context"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

// GameCreatedInput is a created game as its event carries it.
type GameCreatedInput struct {
	ID              int
	Name            string
	DefaultLeagueID int
	StartDate       time.Time
	EndDate         time.Time
	Status          string
}

// OnCreated reacts to a game being created. Delivery is at least once, so what
// it does must be safe to repeat.
func (u *UseCase) OnCreated(ctx context.Context, in GameCreatedInput) error {
	status, err := game.ParseStatus(in.Status)
	if err != nil {
		return err
	}
	u.games.Announce(ctx, &game.Entity{
		ID:              in.ID,
		Name:            in.Name,
		DefaultLeagueID: in.DefaultLeagueID,
		StartDate:       in.StartDate,
		EndDate:         in.EndDate,
		Status:          status,
	})
	return nil
}
