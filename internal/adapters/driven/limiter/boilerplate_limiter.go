package limiter

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

// BoilerplateRateLimiter limits each client with the in-process limiter.
type BoilerplateRateLimiter struct {
	limiters *registry.RateLimiterRegistry
}

func NewBoilerplateRateLimiter(r *registry.RateLimiterRegistry) *BoilerplateRateLimiter {
	return &BoilerplateRateLimiter{limiters: r}
}

func (l *BoilerplateRateLimiter) Allow(_ context.Context, key string) bool {
	return l.limiters.Local.Allow(key)
}

var _ boilerplate.DrivenRateLimiter = (*BoilerplateRateLimiter)(nil)
