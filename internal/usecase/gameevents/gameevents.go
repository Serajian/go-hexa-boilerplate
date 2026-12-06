// Package gameevents holds the use cases that react to game events, whichever
// service sent them.
package gameevents

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

// gameService is what these use cases need from the game domain.
type gameService interface {
	Announce(ctx context.Context, g *game.Entity)
}

type UseCase struct {
	games gameService
}

func New(games gameService) *UseCase {
	return &UseCase{games: games}
}
