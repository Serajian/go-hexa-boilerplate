package registry

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/config"
	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/infrastructure/ratelimiter"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/redis/go-redis/v9"
)

type RateLimiterRegistry struct {
	Local  infrastructure.LocalRateLimiter
	Shared infrastructure.SharedRateLimiter
}

func NewRateLimiterRegistry(ctx context.Context, rdb *redis.Client) *RateLimiterRegistry {
	locCfg := config.RateLimiter().Local
	loc := ratelimiter.NewLocalRateLimiter(
		ctx,
		locCfg.Rate,
		locCfg.Burst,
		locCfg.IdleTTL,
		locCfg.CleanupTick,
	)

	shared := ratelimiter.NewSharedRateLimiter(rdb)

	logger.From(ctx).Info("rate limiter initialized")

	return &RateLimiterRegistry{
		Local:  loc,
		Shared: shared,
	}
}
