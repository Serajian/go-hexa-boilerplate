package ports

import (
	"boilerplate/internal/core/entities"
	"boilerplate/internal/core/params"
)

type GameRepository interface {
	CreateGame(p params.CreateGame) error
	GetGameByName(p params.GetGamesByName) (*entities.GameEntity, error)
	GetGameByID(p params.GetGamesByID) (*entities.GameEntity, error)
}
