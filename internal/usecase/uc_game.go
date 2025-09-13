package usecase

import (
	"context"

	"boilerplate/internal/adapters/driving/http/dto"
	"boilerplate/internal/core/entities"
	"boilerplate/internal/core/params"
	"boilerplate/internal/ports"
)

type GameAdmin struct {
	repo ports.GameRepository
}

func NewGameAdmin(repo ports.GameRepository) *GameAdmin {
	return &GameAdmin{
		repo: repo,
	}
}

func (g *GameAdmin) ExecuteCreateGame(
	ctx context.Context,
	gameData entities.GameEntity,
) (*dto.CreateGameResponse, error) {
	err := g.repo.CreateGame(params.CreateGame{
		CTX:  ctx,
		Game: &gameData,
	})
	if err != nil {
		return nil, err
	}

	return &dto.CreateGameResponse{
		Message: "success",
	}, nil
}

func (g *GameAdmin) ExecuteGetGameByName(
	ctx context.Context,
	name string,
) (*dto.GetGameResponse, error) {
	game, err := g.repo.GetGameByName(params.GetGamesByName{
		CTX:  ctx,
		Name: name,
	})
	if err != nil {
		return nil, err
	}
	return &dto.GetGameResponse{Game: game}, nil
}

func (g *GameAdmin) ExecuteGetGameByID(ctx context.Context, id int) (*dto.GetGameResponse, error) {
	game, err := g.repo.GetGameByID(params.GetGamesByID{
		CTX: ctx,
		ID:  id,
	})
	if err != nil {
		return nil, err
	}
	return &dto.GetGameResponse{Game: game}, nil
}
