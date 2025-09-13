package params

import (
	"context"

	"boilerplate/internal/core/valueobj"

	"boilerplate/internal/core/entities"
)

type CreateGame struct {
	CTX  context.Context
	Game *entities.GameEntity
}

type GetGames struct {
	CTX context.Context
}

type GetGameByName struct {
	CTX  context.Context
	Name string
}

type GetGameByID struct {
	CTX context.Context
	ID  int
}

type UpdateGameByID struct {
	CTX             context.Context
	ID              int                  `json:"id"`
	Name            *string              `json:"name"`
	DefaultLeagueID *int                 `json:"default_league_id"`
	StartDate       *valueobj.Time       `json:"start_date"`
	EndDate         *valueobj.Time       `json:"end_date"`
	Status          *valueobj.GameStatus `json:"status"`
}
