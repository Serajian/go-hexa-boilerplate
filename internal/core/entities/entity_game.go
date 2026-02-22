package entities

import (
	"boilerplate/internal/core/values"
)

type GameEntity struct {
	ID              int               `json:"id"`
	Name            string            `json:"name"`
	DefaultLeagueID int               `json:"default_league_id"`
	StartDate       values.Time       `json:"start_date"`
	EndDate         values.Time       `json:"end_date"`
	Status          values.GameStatus `json:"status"`
	IAT             values.Time       `json:"i_at"`
	UAT             values.Time       `json:"u_at"`
	DAT             *values.Time      `json:"d_at"`
}
