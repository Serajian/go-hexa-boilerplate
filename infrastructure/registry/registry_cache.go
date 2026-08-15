package registry

import (
	"context"
	"sync"

	"github.com/Serajian/go-hexa-boilerplate/config"
	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/infrastructure/cacher"
	"github.com/Serajian/go-hexa-boilerplate/pkg/cacheutil"
	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/redis/go-redis/v9"
)

const cacheScanBatch = 256

type CacheRegistry struct {
	mu     sync.RWMutex
	cacher infrastructure.Cacher
	redis  *redis.Client
}

func NewCacheRegistry(ctx context.Context, redisClient *redis.Client) (*CacheRegistry, error) {
	if redisClient == nil {
		return nil, errs.InternalErr("cache registry: redis is nil")
	}

	cfg := config.Cache()

	c, err := cacher.NewRistretto(cfg.NumCounters, cfg.MaxCost, cfg.BufferItems, cfg.TTLTickers)
	if err != nil {
		return nil, err
	}

	logger.From(ctx).
		Info("cache initialized", "num_counters", cfg.NumCounters, "max_cost", cfg.MaxCost, "buffer_items", cfg.BufferItems, "ttl", cfg.TTLTickers)
	return &CacheRegistry{cacher: c, redis: redisClient}, nil
}

func (r *CacheRegistry) Close(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.cacher != nil {
		r.cacher.Close(ctx)
	}
}

func (r *CacheRegistry) Cacher() infrastructure.Cacher {
	return r.cacher
}

func (r *CacheRegistry) SubInvalidation(ctx context.Context) error {
	channel := config.Keys().Cache.InvalidationKey
	pubSub := r.redis.Subscribe(ctx, channel)
	defer func() { _ = pubSub.Close() }()

	subMsg, errRec := pubSub.Receive(ctx)
	if errRec != nil {
		logger.From(ctx).Fatal("receive subscription failed", "error", errRec.Error())
		return errRec
	}

	logger.From(ctx).Info("cache subscription started", "channel", channel, "sub_msg", subMsg)

	for {
		message, err := pubSub.ReceiveMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				logger.From(ctx).Info("cache subscription stopped by context")
				return nil
			}

			logger.From(ctx).Error("cache subscription receive message failed", "err", err.Error())
			continue
		}

		if message.Payload == config.Keys().Cache.ClearSignal {
			r.cacher.Clear(ctx)
			continue
		}

		r.cacher.Delete(ctx, message.Payload)
		r.redis.Del(ctx, message.Payload)
	}
}

func (r *CacheRegistry) PubInvalidation(ctx context.Context, key string) {
	if err := r.redis.Publish(ctx, config.Keys().Cache.InvalidationKey, key).Err(); err != nil {
		logger.From(ctx).Error("cache publish invalidation", "err", err.Error())
	}
}

// --- cache control (purge), shared across instances via redis ---

// ClearCache purges every cached data entry from both tiers and broadcasts the
// purge so other instances clear their in-process cache too.
func (r *CacheRegistry) ClearCache(ctx context.Context) error {
	if err := r.scanDelete(ctx, config.Keys().Cache.DataKeyPattern); err != nil {
		return err
	}

	cacheutil.Clear(ctx, r.cacher)
	r.PubInvalidation(ctx, config.Keys().Cache.ClearSignal)
	return nil
}

func (r *CacheRegistry) scanDelete(ctx context.Context, pattern string) error {
	iter := r.redis.Scan(ctx, 0, pattern, cacheScanBatch).Iterator()

	batch := make([]string, 0, cacheScanBatch)
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := r.redis.Del(ctx, batch...).Err(); err != nil {
			return errs.UnavailableErr("cache: delete keys failed").WithErr(err)
		}
		batch = batch[:0]
		return nil
	}

	for iter.Next(ctx) {
		batch = append(batch, iter.Val())
		if len(batch) >= cacheScanBatch {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	if err := iter.Err(); err != nil {
		return errs.UnavailableErr("cache: scan keys failed").WithErr(err)
	}

	return flush()
}
