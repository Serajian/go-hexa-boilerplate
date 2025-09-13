package entities

import (
	"boilerplate/internal/core/valueobj"
)

type GameEntity struct {
	ID              int                 `json:"id"`
	Name            string              `json:"name"`
	DefaultLeagueID int                 `json:"default_league_id"`
	StartDate       valueobj.Time       `json:"start_date"`
	EndDate         valueobj.Time       `json:"end_date"`
	Status          valueobj.GameStatus `json:"status"`
	IAT             valueobj.Time       `json:"i_at"`
	UAT             valueobj.Time       `json:"u_at"`
	DAT             *valueobj.Time      `json:"d_at"`
}
