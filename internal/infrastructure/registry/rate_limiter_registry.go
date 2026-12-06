package registry

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/ratelimiter"

	"github.com/redis/go-redis/v9"
)

type RateLimiterRegistry struct {
	Local  *ratelimiter.LocalRateLimiter
	Shared *ratelimiter.SharedRateLimiter
}

func NewRateLimiterRegistry(
	ctx context.Context,
	rdb *redis.Client,
	log *logger.Logger,
) *RateLimiterRegistry {
	loc := ratelimiter.NewLocalRateLimiter(
		ctx,
		ratelimiter.LocalRate,
		ratelimiter.LocalBurst,
		ratelimiter.LocalIdleTTL,
		ratelimiter.LocalCleanupTick,
	)

	shared := ratelimiter.NewSharedRateLimiter(rdb)

	log.Info(ctx, "rate limiter initialized")

	return &RateLimiterRegistry{
		Local:  loc,
		Shared: shared,
	}
}
