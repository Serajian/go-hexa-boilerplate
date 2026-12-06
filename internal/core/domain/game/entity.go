package game

import (
	"fmt"
	"strings"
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

// validate reports the first rule e breaks: a game has a known status, a
// name, and both dates, the end not before the start.
func (e *Entity) validate() error {
	if err := e.Status.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(e.Name) == "" {
		return ErrInvalidName
	}
	if e.StartDate.IsZero() || e.EndDate.IsZero() || e.EndDate.Before(e.StartDate) {
		return ErrInvalidDates
	}
	return nil
}

// apply writes the changes onto e when the game they make is valid; on error e
// is untouched. Fields are checked together, so a new end date is judged
// against the start date it will have.
func (e *Entity) apply(c Changes) error {
	next := *e
	if c.Status != nil {
		next.Status = *c.Status
	}
	if c.Name != nil {
		next.Name = *c.Name
	}
	if c.DefaultLeagueID != nil {
		next.DefaultLeagueID = *c.DefaultLeagueID
	}
	if c.StartDate != nil {
		next.StartDate = *c.StartDate
	}
	if c.EndDate != nil {
		next.EndDate = *c.EndDate
	}
	if err := next.validate(); err != nil {
		return err
	}
	*e = next
	return nil
}

func (e *Entity) ShortString() string {
	return fmt.Sprintf("id: %d, name: %s,def_lg_id: %d ", e.ID, e.Name, e.DefaultLeagueID)
}
