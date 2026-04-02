package infrastructure

import (
	"context"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/config"
)

type LocalRateLimiter interface {
	Allow(ip string) bool
}

type SharedRateLimiter interface {
	Allow(ctx context.Context, key string, rule config.RateLimitRule) (*RateLimitResult, error)
}

type RateLimitResult struct {
	Allowed    bool
	Remaining  int
	RetryAfter time.Duration
	ResetAfter time.Duration
	Limit      int
}
