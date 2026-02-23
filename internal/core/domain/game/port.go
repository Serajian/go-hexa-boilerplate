package game

import (
	"context"
)

type Driving interface {
	Make(ctx context.Context, gameData *Entity) error
	GetByID(ctx context.Context, id int) (*Entity, error)
	EditByID(ctx context.Context, editData *Entity) (*Entity, error)
	RemoveByID(ctx context.Context, id int) error
}

// Interfaces for Repository Adapters

type Repository interface {
	Create(ctx context.Context, entity *Entity) error
	ReadByID(ctx context.Context, id int) (*Entity, error)
	UpdateByID(ctx context.Context, game *Entity) (*Entity, error)
	DeleteByID(ctx context.Context, id int) error
}

type Publisher interface {
	ProduceTest(ctx context.Context, topic, key string, msg interface{}) error
}
