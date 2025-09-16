package ports

import (
	"context"

	"boilerplate/internal/adapters/driving/http/dto"
	"boilerplate/internal/core/entities"
	"boilerplate/internal/core/params"
)

type GameAdminUC interface {
	ExecuteCreateGame(
		ctx context.Context,
		gameData entities.GameEntity,
	) (*dto.CreateGameResponse, error)
	ExecuteGetGameByName(ctx context.Context, name string) (*dto.GetGameResponse, error)
	ExecuteGetGameByID(ctx context.Context, id int) (*dto.GetGameResponse, error)
	ExecuteGetGames(ctx context.Context) (*dto.GetGamesResponse, error)
	ExecuteUpdateGamesByID(data params.UpdateGameByID) (*dto.UpdateGameResponse, error)
}
