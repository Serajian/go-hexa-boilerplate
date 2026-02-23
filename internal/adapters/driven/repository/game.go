package repository

import (
	"context"
	"fmt"

	"boilerplate/infrastructure/registry"
	"boilerplate/internal/core/domain/game"
	"boilerplate/pkg/dbscanner"
	"boilerplate/pkg/errs"
)

type GameRepository struct {
	db *registry.DBRegistry
}

func NewGameRepository(db *registry.DBRegistry) *GameRepository {
	return &GameRepository{db: db}
}

func (g *GameRepository) Create(ctx context.Context, gameData *game.Entity) error {
	const query string = `
INSERT INTO games (name,default_league_id,start_date,end_date,game_status)
VALUES ($1,$2,$3,$4,$5)
ON CONFLICT (name, start_date, end_date) DO NOTHING 
`
	result, err := g.db.GetPostgres().
		ExecContext(ctx, query, gameData.Name, gameData.DefaultLeagueID, gameData.StartDate, gameData.EndDate, gameData.Status)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("%w: game %s already exists", errs.ErrDuplicateEntry, gameData.Name)
	}
	return nil
}

func (g *GameRepository) ReadByID(ctx context.Context, id int) (*game.Entity, error) {
	const query string = `
SELECT id,name,default_league_id,start_date,end_date,game_status,i_at,u_at,d_at
FROM games
WHERE id = $1 AND d_at IS NULL
`

	row := g.db.GetPostgres().QueryRowContext(ctx, query, id)

	return dbscanner.ScanGame(row)
}

func (g *GameRepository) UpdateByID(ctx context.Context, game *game.Entity) (*game.Entity, error) {
	const query string = `
UPDATE games
SET
    name = COALESCE($2, name),
    default_league_id = COALESCE($3, default_league_id),
    start_date = COALESCE($4, start_date),
    end_date = COALESCE($5, end_date),
    game_status = COALESCE($6, game_status)
WHERE id = $1 AND d_at IS NULL
RETURNING id, name, default_league_id, start_date, end_date, game_status, i_at, u_at, d_at;
`
	row := g.db.GetPostgres().
		QueryRowContext(ctx, query, game.ID, game.Name, game.DefaultLeagueID, game.StartDate, game.EndDate, game.Status)

	return dbscanner.ScanGame(row)
}

func (g *GameRepository) DeleteByID(ctx context.Context, id int) error {
	const query string = `
UPDATE games
SET d_at = now(),
WHERE id = $1 AND d_at IS NULL
`
	result, err := g.db.GetPostgres().ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("%w: game %d not found", errs.ErrNotFound, id)
	}

	return nil
}

var _ game.Driven = (*GameRepository)(nil)
