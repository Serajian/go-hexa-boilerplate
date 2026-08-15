package cacher

import (
	"context"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/dgraph-io/ristretto/v2"
)

type Ristretto struct {
	Cache *ristretto.Cache[string, any]
}

func NewRistretto(numCounters, maxCost, bufferItems, ttlTicker int64) (*Ristretto, error) {
	cfg := &ristretto.Config[string, any]{
		NumCounters:            numCounters,
		MaxCost:                maxCost,
		BufferItems:            bufferItems,
		TtlTickerDurationInSec: ttlTicker,
	}

	c, err := ristretto.NewCache(cfg)
	if err != nil {
		return nil, err
	}
	return &Ristretto{Cache: c}, nil
}

func (r *Ristretto) SetWithTTL(
	ctx context.Context,
	key string,
	value any,
	ttl time.Duration,
) bool {
	return r.SetWithCostTTL(ctx, key, value, 1, ttl)
}

func (r *Ristretto) SetWithCostTTL(
	ctx context.Context,
	key string,
	value any,
	cost int64,
	ttl time.Duration,
) bool {
	if r == nil || r.Cache == nil {
		return false
	}

	if cost <= 0 {
		cost = 1
	}

	ok := r.Cache.SetWithTTL(key, value, cost, ttl)
	if !ok {
		logger.From(ctx).Warn("cache set failed", "key", key)
		return false
	}

	return true
}

func (r *Ristretto) Get(ctx context.Context, key string) (any, bool) {
	if r == nil || r.Cache == nil {
		logger.From(ctx).Warn("cache is nil for get", "key", key)
		return nil, false
	}
	return r.Cache.Get(key)
}

func (r *Ristretto) Delete(ctx context.Context, key string) {
	if r == nil || r.Cache == nil {
		logger.From(ctx).Warn("cache is nil for delete", "key", key)
		return
	}
	r.Cache.Del(key)
}

func (r *Ristretto) Clear(ctx context.Context) {
	if r == nil || r.Cache == nil {
		logger.From(ctx).Warn("cache is nil for clear")
		return
	}
	r.Cache.Clear()
}

func (r *Ristretto) Close(ctx context.Context) {
	if r.Cache != nil {
		r.Cache.Close()
	}
	logger.From(ctx).Warn("cache closed")
}

var _ infrastructure.Cacher = (*Ristretto)(nil)
