package db

import (
	"fmt"

	"boilerplate/infrastructure/registry"
	"boilerplate/internal/core/entities"
	"boilerplate/internal/core/params"
	"boilerplate/internal/ports"
	"boilerplate/pkg/apperror"
)

type PostgresGame struct {
	db *registry.DBRegistry
}

func NewPostgresGame(db *registry.DBRegistry) *PostgresGame {
	return &PostgresGame{db: db}
}

func (pg *PostgresGame) CreateGame(p params.CreateGame) error {
	const query string = `
INSERT INTO games (name,default_league_id,start_date,end_date,game_status)
VALUES ($1,$2,$3,$4,$5)
ON CONFLICT (name, start_date, end_date) DO NOTHING 
`
	result, err := pg.db.GetPostgres().
		ExecContext(p.CTX, query, p.Game.Name, p.Game.DefaultLeagueID, p.Game.StartDate.TT(), p.Game.EndDate.TT(), p.Game.Status)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: game %s already exists", apperror.ErrDuplicateEntry, p.Game.Name)
	}
	return nil
}

func (pg *PostgresGame) GetGameByName(p params.GetGamesByName) (*entities.GameEntity, error) {
	const query string = `
SELECT id,name,default_league_id,start_date,end_date,game_status,i_at,u_at,d_at
FROM games
WHERE name = $1
`
	var game entities.GameEntity
	err := pg.db.GetPostgres().QueryRowContext(p.CTX, query, p.Name).Scan(
		&game.ID,
		&game.Name,
		&game.DefaultLeagueID,
		&game.StartDate,
		&game.EndDate,
		&game.Status,
		&game.IAT,
		&game.UAT,
		&game.DAT,
	)
	if err != nil {
		return nil, err
	}
	return &game, nil
}

func (pg *PostgresGame) GetGameByID(p params.GetGamesByID) (*entities.GameEntity, error) {
	const query string = `
SELECT id,name,default_league_id,start_date,end_date,game_status,i_at,u_at,d_at
FROM games
WHERE id = $1
`
	var game entities.GameEntity
	err := pg.db.GetPostgres().QueryRowContext(p.CTX, query, p.ID).Scan(
		&game.ID,
		&game.Name,
		&game.DefaultLeagueID,
		&game.StartDate,
		&game.EndDate,
		&game.Status,
		&game.IAT,
		&game.UAT,
		&game.DAT,
	)
	if err != nil {
		return nil, err
	}
	return &game, nil
}

var _ ports.GameRepository = (*PostgresGame)(nil)
