package dto

import "time"

// The binding:"required" tags mark the required fields in the Swagger spec;
// each request's Validate enforces them.

type CreateGameRequest struct {
	Name            string    `json:"name"              binding:"required"`
	DefaultLeagueID int       `json:"default_league_id" binding:"required"`
	StartDate       time.Time `json:"start_date"        binding:"required"`
	EndDate         time.Time `json:"end_date"          binding:"required"`
	Status          string    `json:"status"            binding:"required" enums:"ACTIVE,INACTIVE"`
}

// Validate reports every required field the request lacks.
func (r *CreateGameRequest) Validate() error {
	return required(map[string]bool{
		"name":              r.Name != "",
		"default_league_id": r.DefaultLeagueID != 0,
		"start_date":        !r.StartDate.IsZero(),
		"end_date":          !r.EndDate.IsZero(),
		"status":            r.Status != "",
	})
}

type CreateGameResponse struct {
	Message string `json:"message"`
	Game    *Game  `json:"game"`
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
	Name            *string    `json:"name,omitempty"`
	DefaultLeagueID *int       `json:"default_league_id,omitempty"`
	StartDate       *time.Time `json:"start_date,omitempty"`
	EndDate         *time.Time `json:"end_date,omitempty"`
	Status          *string    `json:"status,omitempty"            enums:"ACTIVE,INACTIVE"`
}

// Validate accepts every request: each field is optional.
func (r *UpdateGameRequest) Validate() error { return nil }

type UpdateGameResponse struct {
	Message string `json:"message"`
	Game    *Game  `json:"game"`
}
