package game

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
)

type DrivenRepository interface {
	Create(ctx context.Context, entity *Entity) error
	// ReadByID returns a game to show; it may be a little out of date.
	ReadByID(ctx context.Context, id int) (*Entity, error)
	// UpdateByID hands change the game as it is stored now and stores what change
	// makes of it; nobody else changes the game in between. When change fails,
	// nothing is stored and its error is returned.
	UpdateByID(ctx context.Context, id int, change func(*Entity) error) (*Entity, error)
	DeleteByID(ctx context.Context, id int) error
	// List returns one page of the games, by id.
	List(ctx context.Context, req page.Request) (page.Result[*Entity], error)
	// ListAfter returns the games after req.After, by id; ErrInvalidCursor for
	// a cursor it did not issue.
	ListAfter(ctx context.Context, req page.CursorRequest) (page.CursorResult[*Entity], error)
}

// DrivenEventPublisher tells the rest of the system what happened to games.
// Each method is one business event; how it travels is the adapter's affair.
type DrivenEventPublisher interface {
	GameCreated(ctx context.Context, g *Entity) error
}

// DrivenLogger records the business events of the game domain. Technical
// failures are logged by the adapter where they happen, not here.
type DrivenLogger interface {
	Info(ctx context.Context, msg string, keyVals ...any)
	Error(ctx context.Context, msg string, keyVals ...any)
}
