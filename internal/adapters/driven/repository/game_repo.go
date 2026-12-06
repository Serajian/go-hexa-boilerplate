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
	pg *sql.DB
}

func NewGameRepository(db *registry.DBRegistry) (*GameRepository, error) {
	pg, err := db.Postgres()
	if err != nil {
		return nil, err
	}
	return &GameRepository{pg: pg}, nil
}

// Create stores gameData and sets its ID; a live game with the same name and
// dates is ErrDuplicate.
func (g *GameRepository) Create(ctx context.Context, gameData *game.Entity) error {
	const query string = `
INSERT INTO games (name,default_league_id,start_date,end_date,game_status)
VALUES ($1,$2,$3,$4,$5)
RETURNING id`
	err := g.pg.QueryRowContext(ctx, query,
		gameData.Name,
		gameData.DefaultLeagueID,
		gameData.StartDate,
		gameData.EndDate,
		gameData.Status,
	).Scan(&gameData.ID)
	switch {
	case sqlscan.IsUniqueViolation(err):
		return game.ErrDuplicate
	case err != nil:
		return game.ErrInternal.Wrap(err)
	}
	return nil
}

func (g *GameRepository) ReadByID(ctx context.Context, id int) (*game.Entity, error) {
	const query string = `SELECT ` + gameColumns + ` FROM games WHERE id = $1 AND d_at IS NULL`

	return readGame(sqlscan.One(ctx, g.pg, query, scanGame, id))
}

// ReadForEdit is ReadByID: what the database answers is never out of date.
func (g *GameRepository) ReadForEdit(ctx context.Context, id int) (*game.Entity, error) {
	return g.ReadByID(ctx, id)
}

// UpdateByID writes every field of e; the service has already merged the
// changes into the stored game. Changing the name or dates onto another live
// game's is ErrDuplicate.
func (g *GameRepository) UpdateByID(ctx context.Context, e *game.Entity) (*game.Entity, error) {
	const query string = `
UPDATE games
SET name = $2, default_league_id = $3, start_date = $4, end_date = $5, game_status = $6
WHERE id = $1 AND d_at IS NULL
RETURNING ` + gameColumns
	return readGame(sqlscan.One(ctx, g.pg, query, scanGame,
		e.ID, e.Name, e.DefaultLeagueID, e.StartDate, e.EndDate, e.Status))
}

func (g *GameRepository) DeleteByID(ctx context.Context, id int) error {
	const query string = `
UPDATE games
SET d_at = now()
WHERE id = $1 AND d_at IS NULL
`
	result, err := g.pg.ExecContext(ctx, query, id)
	if err != nil {
		return game.ErrInternal.Wrap(err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return game.ErrInternal.Wrap(err)
	}
	if rows == 0 {
		return game.ErrNotFound
	}

	return nil
}

// gameColumns are the columns scanGame reads, in its order.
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

// readGame maps the error of a statement returning one game to the domain's
// errors.
func readGame(g *game.Entity, err error) (*game.Entity, error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, game.ErrNotFound
	case sqlscan.IsUniqueViolation(err):
		return nil, game.ErrDuplicate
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
