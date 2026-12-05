package infrastructure

import (
	"context"
	"time"
)

type LocalRateLimiter interface {
	Allow(ip string) bool
}

type SharedRateLimiter interface {
	Allow(ctx context.Context, key string, rule RateLimitRule) (*RateLimitResult, error)
}

// RateLimitRule is a rate-limiting policy: Rate requests per Period, with up to
// Burst at once. Name identifies it in logs and metrics.
type RateLimitRule struct {
	Name   string
	Rate   int
	Period time.Duration
	Burst  int
}

type RateLimitResult struct {
	Allowed    bool
	Remaining  int
	RetryAfter time.Duration
	ResetAfter time.Duration
	Limit      int
}
