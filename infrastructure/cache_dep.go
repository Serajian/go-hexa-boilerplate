package infrastructure

import (
	"context"
	"time"
)

type Cacher interface {
	SetWithTTL(ctx context.Context, key string, value any, ttl time.Duration) bool
	SetWithCostTTL(ctx context.Context, key string, value any, cost int64, ttl time.Duration) bool

	Get(ctx context.Context, key string) (any, bool)
	Delete(ctx context.Context, key string)
	Clear(ctx context.Context)
	Close(ctx context.Context)
}
