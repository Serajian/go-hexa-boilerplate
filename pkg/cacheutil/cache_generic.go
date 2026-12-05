package cacheutil

import (
	"context"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
)

func Set[T any](
	ctx context.Context,
	cacher infrastructure.Cacher,
	key string,
	value T,
	ttl time.Duration,
) bool {
	if cacher == nil {
		return false
	}
	return cacher.SetWithTTL(ctx, key, value, ttl)
}

func SetWithCost[T any](
	ctx context.Context,
	cacher infrastructure.Cacher,
	key string,
	value T,
	cost int64,
	ttl time.Duration,
) bool {
	if cacher == nil {
		return false
	}
	return cacher.SetWithCostTTL(ctx, key, value, cost, ttl)
}

func Get[T any](
	ctx context.Context,
	cacher infrastructure.Cacher,
	key string,
) (T, bool) {
	var zero T
	if cacher == nil {
		return zero, false
	}
	value, ok := cacher.Get(ctx, key)
	if !ok {
		return zero, false
	}
	typedValue, ok := value.(T)
	if !ok {
		logger.From(ctx).Warn(
			"cache type mismatch",
			"key", key,
		)
		return zero, false
	}
	return typedValue, true
}

func Delete(
	ctx context.Context,
	cacher infrastructure.Cacher,
	key string,
) {
	if cacher == nil {
		return
	}
	cacher.Delete(ctx, key)
}

func Clear(ctx context.Context, cacher infrastructure.Cacher) {
	if cacher == nil {
		return
	}
	cacher.Clear(ctx)
}
