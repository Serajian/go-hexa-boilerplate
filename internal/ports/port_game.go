package ports

import (
	"boilerplate/internal/core/entities"
	"boilerplate/internal/core/params"
)

type GameRepository interface {
	CreateGame(p params.CreateGame) error
	GetGameByName(p params.GetGameByName) (*entities.GameEntity, error)
	GetGameByID(p params.GetGameByID) (*entities.GameEntity, error)
	GetGames(p params.GetGames) ([]entities.GameEntity, error)
	UpdateGameByID(p params.UpdateGameByID) (*entities.GameEntity, error)
}
