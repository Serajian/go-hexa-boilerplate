package dto

import (
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

type CreateGameRequest struct {
	Name            string          `json:"name"              binding:"required"`
	DefaultLeagueID int             `json:"default_league_id" binding:"required"`
	StartDate       time.Time       `json:"start_date"        binding:"required"`
	EndDate         time.Time       `json:"end_date"          binding:"required"`
	Status          game.StatusType `json:"status"            binding:"required"`
}

type CreateGameResponse struct {
	Message string `json:"message"`
}

type GetGamesResponse struct {
	Games []game.Entity `json:"games"`
}

type GetGameResponse struct {
	Game *game.Entity `json:"game"`
}

type UpdateGameRequest struct {
	ID              int              `json:"id"                          binding:"required"`
	Name            *string          `json:"name,omitempty"`
	DefaultLeagueID *int             `json:"default_league_id,omitempty"`
	StartDate       *time.Time       `json:"start_date,omitempty"`
	EndDate         *time.Time       `json:"end_date,omitempty"`
	Status          *game.StatusType `json:"status,omitempty"`
}

type UpdateGameResponse struct {
	Message string       `json:"message"`
	Game    *game.Entity `json:"game"`
}
