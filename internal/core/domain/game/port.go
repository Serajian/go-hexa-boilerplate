package game

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
)

// Interfaces for DrivenRepository Adapters

type DrivenRepository interface {
	Create(ctx context.Context, entity *Entity) error
	ReadByID(ctx context.Context, id int) (*Entity, error)
	UpdateByID(ctx context.Context, game *Entity) (*Entity, error)
	DeleteByID(ctx context.Context, id int) error
	// List returns one page of the games, by id.
	List(ctx context.Context, req page.Request) (page.Result[*Entity], error)
	// ListAfter returns the games after req.After, by id; ErrInvalidCursor for
	// a cursor it did not issue.
	ListAfter(ctx context.Context, req page.CursorRequest) (page.CursorResult[*Entity], error)
}

type DrivenPublisher interface {
	ProduceTest(ctx context.Context, topic, key string, msg interface{}) error
}

// DrivenLogger records the business events of the game domain. Technical
// failures are logged by the adapter where they happen, not here.
type DrivenLogger interface {
	Info(ctx context.Context, msg string, keyVals ...any)
	Error(ctx context.Context, msg string, keyVals ...any)
}
