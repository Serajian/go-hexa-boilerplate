package limiter

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/ratelimiter"
)

// sharedLimiter is what BoilerplateSharedRateLimiter needs from the limiter in
// Redis.
type sharedLimiter interface {
	Allow(ctx context.Context, key string, rule ratelimiter.Rule) (*ratelimiter.Result, error)
}

// BoilerplateSharedRateLimiter counts the requests a client makes to all the
// instances together. While Redis does not answer, next decides.
type BoilerplateSharedRateLimiter struct {
	next   boilerplate.DrivenRateLimiter
	shared sharedLimiter
	log    *logger.Logger
}

func NewBoilerplateSharedRateLimiter(
	next boilerplate.DrivenRateLimiter,
	shared sharedLimiter,
	log *logger.Logger,
) *BoilerplateSharedRateLimiter {
	return &BoilerplateSharedRateLimiter{next: next, shared: shared, log: log}
}

func (l *BoilerplateSharedRateLimiter) Allow(ctx context.Context, key string) bool {
	res, err := l.shared.Allow(ctx, key, ratelimiter.Rule{
		Name:   "client",
		Rate:   ratelimiter.SharedRate,
		Period: ratelimiter.SharedPeriod,
		Burst:  ratelimiter.SharedBurst,
	})
	if err != nil {
		l.log.Warn(ctx, "shared rate limiter did not answer", "error", err.Error())
		return l.next.Allow(ctx, key)
	}
	return res.Allowed
}

var _ boilerplate.DrivenRateLimiter = (*BoilerplateSharedRateLimiter)(nil)
