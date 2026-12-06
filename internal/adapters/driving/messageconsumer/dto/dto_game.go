// Package dto holds the messages the consumer reads, as docs/asyncapi.yaml
// describes them.
package dto

import "time"

// GameMessage is a game as the game topics carry it: the Game schema of
// docs/asyncapi.yaml. Fields it does not know are ignored.
type GameMessage struct {
	ID              int       `json:"id"`
	Name            string    `json:"name"`
	DefaultLeagueID int       `json:"default_league_id"`
	StartDate       time.Time `json:"start_date"`
	EndDate         time.Time `json:"end_date"`
	Status          string    `json:"status"`
}
