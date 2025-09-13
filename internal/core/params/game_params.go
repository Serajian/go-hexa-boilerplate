package params

import (
	"context"

	"boilerplate/internal/core/entities"
)

type CreateGame struct {
	CTX  context.Context
	Game *entities.GameEntity
}

type GetGamesByName struct {
	CTX  context.Context
	Name string
}

type GetGamesByID struct {
	CTX context.Context
	ID  int
}
