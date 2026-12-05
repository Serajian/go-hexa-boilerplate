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
	Status          StatusType `json:"status"`
	IAT             *time.Time `json:"i_at,omitempty"`
	UAT             *time.Time `json:"u_at,omitempty"`
	DAT             *time.Time `json:"d_at,omitempty"`
}

// Changes lists the fields of a game to update; a nil field keeps its value.
type Changes struct {
	Name            *string
	DefaultLeagueID *int
	StartDate       *time.Time
	EndDate         *time.Time
	Status          *StatusType
}

// apply validates the changes and writes them onto e; on error e is untouched.
func (e *Entity) apply(c Changes) error {
	if c.Status != nil {
		if err := c.Status.Validate(); err != nil {
			return err
		}
		e.Status = *c.Status
	}
	if c.Name != nil {
		e.Name = *c.Name
	}
	if c.DefaultLeagueID != nil {
		e.DefaultLeagueID = *c.DefaultLeagueID
	}
	if c.StartDate != nil {
		e.StartDate = *c.StartDate
	}
	if c.EndDate != nil {
		e.EndDate = *c.EndDate
	}
	return nil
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
