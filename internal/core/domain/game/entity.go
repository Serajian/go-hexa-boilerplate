package game

import (
	"fmt"
	"time"
)

type Entity struct {
	ID              int        `json:"id"`
	Name            string     `json:"name"`
	DefaultLeagueID int        `json:"default_league_id"`
	StartDate       time.Time  `json:"start_date"`
	EndDate         time.Time  `json:"end_date"`
	Status          Status     `json:"status"`
	IAT             *time.Time `json:"i_at,omitempty"`
	UAT             *time.Time `json:"u_at,omitempty"`
	DAT             *time.Time `json:"d_at,omitempty"`
}

func (e *Entity) Public() *Entity {
	e.IAT = nil
	e.UAT = nil
	e.DAT = nil
	return e
}

func (e *Entity) ShortString() string {
	return fmt.Sprintf("id: %d, name: %s,def_lg_id: %d ", e.ID, e.Name, e.DefaultLeagueID)
}
