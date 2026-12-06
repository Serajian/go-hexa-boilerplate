package gameadmin

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
)

// ListGames returns one page of the games, counted from 1, and how many games
// there are in all.
func (u *UseCase) ListGames(ctx context.Context, number, size int) ([]*Game, int, error) {
	res, err := u.games.List(ctx, page.Request{Number: number, Size: size})
	if err != nil {
		return nil, 0, err
	}
	return fromEntities(res.Items), res.Total, nil
}

// ListGamesAfter returns the games after a cursor, or the first ones without
// one, and the cursor to read on from; it is empty when no game follows.
func (u *UseCase) ListGamesAfter(
	ctx context.Context,
	after string,
	size int,
) ([]*Game, string, error) {
	res, err := u.games.ListAfter(ctx, page.CursorRequest{After: after, Size: size})
	if err != nil {
		return nil, "", err
	}
	return fromEntities(res.Items), res.Next, nil
}

func fromEntities(entities []*game.Entity) []*Game {
	games := make([]*Game, 0, len(entities))
	for _, e := range entities {
		games = append(games, fromEntity(e))
	}
	return games
}
