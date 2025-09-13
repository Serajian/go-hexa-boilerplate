package db

import (
	"fmt"

	"boilerplate/internal/core/valueobj"
	"boilerplate/pkg/dbscanner"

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

func (pg *PostgresGame) GetGames(p params.GetGames) ([]entities.GameEntity, error) {
	const query string = `
SELECT id,name,default_league_id,start_date,end_date,game_status,i_at,u_at,d_at
FROM games
WHERE d_at IS NULL
`
	rows, err := pg.db.GetPostgres().QueryContext(p.CTX, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var games []entities.GameEntity
	for rows.Next() {
		game, errRow := dbscanner.ScanGame(rows)
		if errRow != nil {
			return nil, errRow
		}
		games = append(games, *game)
	}

	return games, nil
}

func (pg *PostgresGame) GetGameByName(p params.GetGameByName) (*entities.GameEntity, error) {
	const query string = `
SELECT id,name,default_league_id,start_date,end_date,game_status,i_at,u_at,d_at
FROM games
WHERE name = $1 AND d_at IS NULL
`
	row := pg.db.GetPostgres().QueryRowContext(p.CTX, query, p.Name)

	return dbscanner.ScanGame(row)
}

func (pg *PostgresGame) GetGameByID(p params.GetGameByID) (*entities.GameEntity, error) {
	const query string = `
SELECT id,name,default_league_id,start_date,end_date,game_status,i_at,u_at,d_at
FROM games
WHERE id = $1 AND d_at IS NULL
`

	row := pg.db.GetPostgres().QueryRowContext(p.CTX, query, p.ID)

	return dbscanner.ScanGame(row)
}

func (pg *PostgresGame) UpdateGameByID(p params.UpdateGameByID) (*entities.GameEntity, error) {
	const query string = `
UPDATE games
SET
    name = COALESCE($2, name),
    default_league_id = COALESCE($3, default_league_id),
    start_date = COALESCE($4, start_date),
    end_date = COALESCE($5, end_date),
    game_status = COALESCE($6, game_status)
WHERE id = $1
RETURNING id, name, default_league_id, start_date, end_date, game_status, i_at, u_at, d_at;
`
	row := pg.db.GetPostgres().
		QueryRowContext(p.CTX, query, p.ID, p.Name, p.DefaultLeagueID, valueobj.NullableTime(p.StartDate), valueobj.NullableTime(p.EndDate), p.Status)

	return dbscanner.ScanGame(row)
}

var _ ports.GameRepository = (*PostgresGame)(nil)
