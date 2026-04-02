package ratelimiter

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/config"
	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	redisrate "github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
)

type SharedRateLimiter struct {
	limiter *redisrate.Limiter
}

func NewSharedRateLimiter(rdb *redis.Client) *SharedRateLimiter {
	rl := redisrate.NewLimiter(rdb)
	return &SharedRateLimiter{
		limiter: rl,
	}
}

func (l *SharedRateLimiter) Allow(
	ctx context.Context,
	key string,
	rule config.RateLimitRule,
) (*infrastructure.RateLimitResult, error) {
	res, err := l.limiter.Allow(ctx, key, redisrate.Limit{
		Rate:   rule.Rate,
		Period: rule.Period,
		Burst:  rule.Burst,
	})
	if err != nil {
		return nil, err
	}

	return &infrastructure.RateLimitResult{
		Allowed:    res.Allowed > 0,
		Remaining:  res.Remaining,
		RetryAfter: res.RetryAfter,
		ResetAfter: res.ResetAfter,
		Limit:      rule.Rate,
	}, nil
}
