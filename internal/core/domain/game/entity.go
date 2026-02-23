package game

import (
	"time"
)

type Entity struct {
	ID              int        `json:"id"`
	Name            string     `json:"name"`
	DefaultLeagueID int        `json:"default_league_id"`
	StartDate       time.Time  `json:"start_date"`
	EndDate         time.Time  `json:"end_date"`
	Status          Status     `json:"status"`
	IAT             time.Time  `json:"i_at"`
	UAT             time.Time  `json:"u_at"`
	DAT             *time.Time `json:"d_at"`
}
