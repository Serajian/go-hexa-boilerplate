package dto

import (
	"boilerplate/internal/core/entities"
	"boilerplate/internal/core/valueobj"
)

type CreateGameRequest struct {
	Name            string              `json:"name"`
	DefaultLeagueID int                 `json:"default_league_id"`
	StartDate       valueobj.Time       `json:"start_date"`
	EndDate         valueobj.Time       `json:"end_date"`
	Status          valueobj.GameStatus `json:"status"`
}

type CreateGameResponse struct {
	Message string `json:"message"`
}

type GetGameResponse struct {
	Game *entities.GameEntity `json:"game"`
}
