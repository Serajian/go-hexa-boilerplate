package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/database/sqlscan"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

type GameRepository struct {
	pg    *sql.DB
	cache *registry.CacheRegistry
}

func NewGameRepository(
	db *registry.DBRegistry,
	cache *registry.CacheRegistry,
) (*GameRepository, error) {
	pg, err := db.Postgres()
	if err != nil {
		return nil, err
	}
	return &GameRepository{pg: pg, cache: cache}, nil
}

func (g *GameRepository) Create(ctx context.Context, gameData *game.Entity) error {
	const query string = `
INSERT INTO games (name,default_league_id,start_date,end_date,game_status)
VALUES ($1,$2,$3,$4,$5)
ON CONFLICT (name, start_date, end_date) DO NOTHING 
`
	result, err := g.pg.
		ExecContext(
			ctx,
			query,
			gameData.Name,
			gameData.DefaultLeagueID,
			gameData.StartDate,
			gameData.EndDate,
			gameData.Status,
		)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return game.ErrNotFound.Wrap(err)
		}
		return game.ErrInternal.Wrap(err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return game.ErrInternal.Wrap(err)
	}
	if rows == 0 {
		return game.ErrDuplicate
	}
	return nil
}

func (g *GameRepository) ReadByID(ctx context.Context, id int) (*game.Entity, error) {
	const query string = `
SELECT id,name,default_league_id,start_date,end_date,game_status,i_at,u_at,d_at
FROM games
WHERE id = $1 AND d_at IS NULL
`

	return readGame(sqlscan.One(ctx, g.pg, query, scanGame, id))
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
	return readGame(sqlscan.One(ctx, g.pg, query, scanGame,
		game.ID, game.Name, game.DefaultLeagueID, game.StartDate, game.EndDate, game.Status))
}

func (g *GameRepository) DeleteByID(ctx context.Context, id int) error {
	const query string = `
UPDATE games
SET d_at = now()
WHERE id = $1 AND d_at IS NULL
`
	result, err := g.pg.ExecContext(ctx, query, id)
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

const gameColumns = `id,name,default_league_id,start_date,end_date,game_status,i_at,u_at,d_at`

func (g *GameRepository) List(
	ctx context.Context,
	req page.Request,
) (page.Result[*game.Entity], error) {
	const count = `SELECT count(*) FROM games WHERE d_at IS NULL`
	const query = `SELECT ` + gameColumns + ` FROM games WHERE d_at IS NULL ORDER BY id`

	items, total, err := sqlscan.Page(
		ctx,
		g.pg,
		count,
		query,
		req.Size,
		req.Offset(),
		scanGame,
	)
	if err != nil {
		return page.Result[*game.Entity]{}, game.ErrInternal.Wrap(err)
	}
	return page.Result[*game.Entity]{
		Items:  items,
		Total:  total,
		Number: req.Number,
		Size:   req.Size,
	}, nil
}

// gameCursor is the sort key a ListAfter cursor carries.
type gameCursor struct {
	ID int `json:"id"`
}

func (g *GameRepository) ListAfter(
	ctx context.Context, req page.CursorRequest,
) (page.CursorResult[*game.Entity], error) {
	const query = `SELECT ` + gameColumns + ` FROM games WHERE d_at IS NULL AND id > $1 ORDER BY id`

	var after gameCursor
	if req.After != "" {
		if err := sqlscan.DecodeCursor(req.After, &after); err != nil {
			return page.CursorResult[*game.Entity]{}, game.ErrInvalidCursor.Wrap(err)
		}
	}
	items, more, err := sqlscan.After(ctx, g.pg, query, req.Size, scanGame, after.ID)
	if err != nil {
		return page.CursorResult[*game.Entity]{}, game.ErrInternal.Wrap(err)
	}
	out := page.CursorResult[*game.Entity]{Items: items}
	if more {
		if out.Next, err = sqlscan.EncodeCursor(
			gameCursor{ID: items[len(items)-1].ID},
		); err != nil {
			return page.CursorResult[*game.Entity]{}, game.ErrInternal.Wrap(err)
		}
	}
	return out, nil
}

var _ game.DrivenRepository = (*GameRepository)(nil)

// readGame maps the error of a single-game read to the domain's errors.
func readGame(g *game.Entity, err error) (*game.Entity, error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, game.ErrNotFound
	case err != nil:
		return nil, game.ErrInternal.Wrap(err)
	}
	return g, nil
}

// scanGame reads one games row, in gameColumns order.
func scanGame(row sqlscan.Row) (*game.Entity, error) {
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
		return nil, err
	}
	return &g, nil
}
