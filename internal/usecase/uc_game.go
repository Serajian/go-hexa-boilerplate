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
	game, err := g.repo.GetGameByName(params.GetGameByName{
		CTX:  ctx,
		Name: name,
	})
	if err != nil {
		return nil, err
	}
	return &dto.GetGameResponse{Game: game}, nil
}

func (g *GameAdmin) ExecuteGetGameByID(ctx context.Context, id int) (*dto.GetGameResponse, error) {
	game, err := g.repo.GetGameByID(params.GetGameByID{
		CTX: ctx,
		ID:  id,
	})
	if err != nil {
		return nil, err
	}
	return &dto.GetGameResponse{Game: game}, nil
}

func (g *GameAdmin) ExecuteGetGames(ctx context.Context) (*dto.GetGamesResponse, error) {
	games, err := g.repo.GetGames(params.GetGames{CTX: ctx})
	if err != nil {
		return nil, err
	}

	return &dto.GetGamesResponse{Games: games}, nil
}

func (g *GameAdmin) ExecuteUpdateGamesByID(
	data params.UpdateGameByID,
) (*dto.UpdateGameResponse, error) {
	game, err := g.repo.UpdateGameByID(data)
	if err != nil {
		return nil, err
	}

	var msg string
	if game != nil {
		msg = "update game successfully"
	}
	return &dto.UpdateGameResponse{
		Message: msg,
		Game:    game,
	}, nil
}

var _ ports.GameAdminUC = (*GameAdmin)(nil)
