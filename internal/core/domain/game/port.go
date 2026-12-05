package game

import (
	"context"
)

// Interfaces for DrivenRepository Adapters

type DrivenRepository interface {
	Create(ctx context.Context, entity *Entity) error
	ReadByID(ctx context.Context, id int) (*Entity, error)
	UpdateByID(ctx context.Context, game *Entity) (*Entity, error)
	DeleteByID(ctx context.Context, id int) error
}

type DrivenPublisher interface {
	ProduceTest(ctx context.Context, topic, key string, msg interface{}) error
}
