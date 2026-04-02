package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure/registry"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/model"
	"github.com/Serajian/go-hexa-boilerplate/pkg/cacheutil"
	"github.com/Serajian/go-hexa-boilerplate/pkg/dbscanner"
)

type GameRepository struct {
	db    *registry.DBRegistry
	cache *registry.CacheRegistry
}

func NewGameRepository(db *registry.DBRegistry, cache *registry.CacheRegistry) *GameRepository {
	return &GameRepository{db: db, cache: cache}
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
		if errors.Is(err, sql.ErrNoRows) {
			return game.ErrNotFound.WithErr(err)
		}
		return game.ErrInternal.WithErr(err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return game.ErrInternal.WithErr(err)
	}
	if rows == 0 {
		return game.ErrDuplicate
	}
	return nil
}

func (g *GameRepository) ReadByID(ctx context.Context, id int) (*game.Entity, error) {
	const queryID string = "read_by_id"
	namespace := model.GameNs.String()

	if cached, ok := cacheutil.GetJSON[game.Entity](ctx, g.cache, namespace, queryID, id); ok {
		return cached, nil
	}

	const query string = `
SELECT id,name,default_league_id,start_date,end_date,game_status,i_at,u_at,d_at
FROM games
WHERE id = $1 AND d_at IS NULL
`

	row := g.db.GetPostgres().QueryRowContext(ctx, query, id)

	gameData, err := scanGame(row)
	if err != nil {
		return nil, err
	}

	cacheutil.SetJSON[game.Entity](ctx, g.cache, namespace, queryID, id, gameData)

	return gameData, nil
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

	return scanGame(row)
}

func (g *GameRepository) DeleteByID(ctx context.Context, id int) error {
	const query string = `
UPDATE games
SET d_at = now()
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
		return game.ErrNotFound
	}

	return nil
}

var _ game.Repository = (*GameRepository)(nil)

func scanGame(row dbscanner.Scanner) (*game.Entity, error) {
	var g game.Entity
	err := row.Scan(
		&g.ID,
		&g.Name,
		&g.DefaultLeagueID,
		&g.StartDate,
		&g.EndDate,
		&g.Status,
		&g.IAT,
		&g.UAT,
		&g.DAT,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, game.ErrNotFound
		}
		return nil, err
	}
	return &g, nil
}
