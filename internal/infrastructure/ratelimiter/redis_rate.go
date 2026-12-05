package ratelimiter

import (
	"context"
	"time"

	redisrate "github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
)

// Rule is a rate-limiting policy: Rate requests per Period, with up to Burst at
// once. Name identifies it in logs and metrics.
type Rule struct {
	Name   string
	Rate   int
	Period time.Duration
	Burst  int
}

// Result is the decision for one request under a Rule.
type Result struct {
	Allowed    bool
	Remaining  int
	RetryAfter time.Duration
	ResetAfter time.Duration
	Limit      int
}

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
	rule Rule,
) (*Result, error) {
	res, err := l.limiter.Allow(ctx, key, redisrate.Limit{
		Rate:   rule.Rate,
		Period: rule.Period,
		Burst:  rule.Burst,
	})
	if err != nil {
		return nil, err
	}

	return &Result{
		Allowed:    res.Allowed > 0,
		Remaining:  res.Remaining,
		RetryAfter: res.RetryAfter,
		ResetAfter: res.ResetAfter,
		Limit:      rule.Rate,
	}, nil
}
