package registry

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/ratelimiter"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
	"github.com/redis/go-redis/v9"
)

type RateLimiterRegistry struct {
	Local  infrastructure.LocalRateLimiter
	Shared infrastructure.SharedRateLimiter
}

func NewRateLimiterRegistry(ctx context.Context, rdb *redis.Client) *RateLimiterRegistry {
	loc := ratelimiter.NewLocalRateLimiter(
		ctx,
		ratelimiter.LocalRate,
		ratelimiter.LocalBurst,
		ratelimiter.LocalIdleTTL,
		ratelimiter.LocalCleanupTick,
	)

	shared := ratelimiter.NewSharedRateLimiter(rdb)

	logger.From(ctx).Info("rate limiter initialized")

	return &RateLimiterRegistry{
		Local:  loc,
		Shared: shared,
	}
}
