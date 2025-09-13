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

type GetGamesResponse struct {
	Games []entities.GameEntity `json:"games"`
}

type GetGameResponse struct {
	Game *entities.GameEntity `json:"game"`
}

type UpdateGameRequest struct {
	ID              int                  `json:"id"                          binding:"required"`
	Name            *string              `json:"name,omitempty"`
	DefaultLeagueID *int                 `json:"default_league_id,omitempty"`
	StartDate       *valueobj.Time       `json:"start_date,omitempty"`
	EndDate         *valueobj.Time       `json:"end_date,omitempty"`
	Status          *valueobj.GameStatus `json:"status,omitempty"`
}

type UpdateGameResponse struct {
	Message string               `json:"message"`
	Game    *entities.GameEntity `json:"game"`
}
