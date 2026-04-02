package registry

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/infrastructure/cache"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"

	"github.com/dgraph-io/ristretto/v2"
)

type CacheRegistry struct {
	mu    sync.RWMutex
	cache infrastructure.Cache
}

func NewCacheRegistry(ctx context.Context) (*CacheRegistry, error) {
	c, err := cache.NewRistretto()
	if err != nil {
		return nil, err
	}

	logger.From(ctx).Info("cache initialized")

	return &CacheRegistry{
		cache: c,
	}, nil
}

func (r *CacheRegistry) Close(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.cache != nil {
		r.cache.Close(ctx)
	}
}

func (r *CacheRegistry) ClearAll(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	logger.From(ctx).Warn("cache cleared: all")

	// close old
	if r.cache != nil {
		r.cache.Close(ctx)
	}

	// create new
	c, err := cache.NewRistretto()
	if err != nil {
		return err
	}

	r.cache = c

	logger.From(ctx).Info("recreated cache")

	return nil
}

func (r *CacheRegistry) Set(ctx context.Context, namespace, queryID string, id int, value []byte) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c := r.getCache()
	if c == nil {
		logger.From(ctx).Error("cache is nil", "namespace", namespace, "queryID", queryID, "id", id)
		return
	}

	key := r.generateKey(namespace, queryID, id)
	if ok := c.Set(key, value, 0); !ok {
		logger.From(ctx).
			Error("cache set rejected", "namespace", namespace, "queryID", queryID, "id", id)
	}
}

func (r *CacheRegistry) SetWithTTL(
	ctx context.Context,
	namespace, queryID string,
	id int,
	value []byte,
	ttl time.Duration,
) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c := r.getCache()
	if c == nil {
		logger.From(ctx).Error("cache is nil", "namespace", namespace, "queryID", queryID, "id", id)
		return
	}

	key := r.generateKey(namespace, queryID, id)

	if ok := c.SetWithTTL(key, value, 0, ttl); !ok {
		logger.From(ctx).
			Error("cache set rejected", "namespace", namespace, "queryID", queryID, "id", id)
	}
}

func (r *CacheRegistry) Get(ctx context.Context, namespace, queryID string, id int) ([]byte, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c := r.getCache()
	if c == nil {
		logger.From(ctx).Error("cache is nil", "namespace", namespace, "queryID", queryID, "id", id)
		return nil, false
	}

	key := r.generateKey(namespace, queryID, id)
	return c.Get(key)
}

func (r *CacheRegistry) Del(ctx context.Context, namespace, queryID string, id int) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	c := r.getCache()
	if c == nil {
		logger.From(ctx).Error("cache is nil", "namespace", namespace, "queryID", queryID, "id", id)
		return
	}

	key := r.generateKey(namespace, queryID, id)
	c.Del(key)
}

// ---- internal helpers (must be called under lock) ----

func (r *CacheRegistry) getCache() *ristretto.Cache[string, []byte] {
	wrapper, ok := r.cache.(*cache.Ristretto)
	if !ok || wrapper.Cache == nil {
		return nil
	}
	return wrapper.Cache
}

func (r *CacheRegistry) generateKey(namespace, queryID string, id int) string {
	return fmt.Sprintf("cache:%s:%s:%d", namespace, queryID, id)
}
