package dto

import (
	"boilerplate/internal/core/entities"
	"boilerplate/internal/core/values"
)

type CreateGameRequest struct {
	Name            string            `json:"name"              binding:"required"`
	DefaultLeagueID int               `json:"default_league_id" binding:"required"`
	StartDate       values.Time       `json:"start_date"        binding:"required"`
	EndDate         values.Time       `json:"end_date"          binding:"required"`
	Status          values.GameStatus `json:"status"            binding:"required"`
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
	ID              int                `json:"id"                          binding:"required"`
	Name            *string            `json:"name,omitempty"`
	DefaultLeagueID *int               `json:"default_league_id,omitempty"`
	StartDate       *values.Time       `json:"start_date,omitempty"`
	EndDate         *values.Time       `json:"end_date,omitempty"`
	Status          *values.GameStatus `json:"status,omitempty"`
}

type UpdateGameResponse struct {
	Message string               `json:"message"`
	Game    *entities.GameEntity `json:"game"`
}
