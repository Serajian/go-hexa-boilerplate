package registry

import (
	"context"
	"errors"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/cacher"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/redis/go-redis/v9"
)

// CacheRegistry owns the instance's cache: it builds it over the Redis client
// that carries invalidations between instances, and closes it.
type CacheRegistry struct {
	cache *cacher.Cache
}

func NewCacheRegistry(
	ctx context.Context,
	redisClient *redis.Client,
	log *logger.Logger,
) (*CacheRegistry, error) {
	if redisClient == nil {
		return nil, errors.New("cache registry: redis is nil")
	}
	c, err := cacher.New(redisClient, log)
	if err != nil {
		return nil, err
	}
	log.Info(ctx, "cache initialized")
	return &CacheRegistry{cache: c}, nil
}

// Cache is what driven adapters read and invalidate through.
func (r *CacheRegistry) Cache() *cacher.Cache {
	return r.cache
}

// Listen applies other instances' invalidations until ctx is done or Close.
func (r *CacheRegistry) Listen(ctx context.Context) error {
	return r.cache.Listen(ctx)
}

func (r *CacheRegistry) Close() {
	r.cache.Close()
}
