package dto

import (
	"time"
)

type CreateGameRequest struct {
	Name            string    `json:"name"              binding:"required"`
	DefaultLeagueID int       `json:"default_league_id" binding:"required"`
	StartDate       time.Time `json:"start_date"        binding:"required"`
	EndDate         time.Time `json:"end_date"          binding:"required"`
	Status          string    `json:"status"            binding:"required" enums:"ACTIVE,INACTIVE"`
}

type CreateGameResponse struct {
	Message string `json:"message"`
}

type Game struct {
	ID              int       `json:"id"`
	Name            string    `json:"name"`
	DefaultLeagueID int       `json:"default_league_id"`
	StartDate       time.Time `json:"start_date"`
	EndDate         time.Time `json:"end_date"`
	Status          string    `json:"status"`
}

type GetGameResponse struct {
	Game *Game `json:"game"`
}

type UpdateGameRequest struct {
	ID              int        `json:"id"                          binding:"required"`
	Name            *string    `json:"name,omitempty"`
	DefaultLeagueID *int       `json:"default_league_id,omitempty"`
	StartDate       *time.Time `json:"start_date,omitempty"`
	EndDate         *time.Time `json:"end_date,omitempty"`
	Status          *string    `json:"status,omitempty"                               enums:"ACTIVE,INACTIVE"`
}

type UpdateGameResponse struct {
	Message string `json:"message"`
	Game    *Game  `json:"game"`
}
