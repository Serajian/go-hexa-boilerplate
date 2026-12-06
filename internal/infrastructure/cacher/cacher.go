// Package cacher is the in-process cache of one instance (ristretto), kept in
// step with the other instances over a Redis channel: Invalidate and
// InvalidateAll drop entries here and tell every other instance to drop them
// too. Redis carries only those messages; no cached value is stored there.
package cacher

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/redis/go-redis/v9"
)

// bus is what Cache needs from the channel shared by the instances.
type bus interface {
	Publish(ctx context.Context, msg string) error
	// Subscribe returns the messages; the channel closes when ctx is done.
	Subscribe(ctx context.Context) (<-chan string, error)
}

// Cache is safe for concurrent use.
type Cache struct {
	local *ristretto.Cache[string, any]
	bus   bus
	log   *logger.Logger

	mu         sync.Mutex
	closed     bool
	stopListen context.CancelFunc
	listening  sync.WaitGroup
}

// New builds the cache, invalidating across instances through client.
func New(client *redis.Client, log *logger.Logger) (*Cache, error) {
	return newCache(redisBus{client: client}, log)
}

func newCache(b bus, log *logger.Logger) (*Cache, error) {
	local, err := ristretto.NewCache(&ristretto.Config[string, any]{
		NumCounters:            numCounters,
		MaxCost:                maxEntries,
		IgnoreInternalCost:     true, // an entry costs the 1 Set gives it
		BufferItems:            bufferItems,
		TtlTickerDurationInSec: ttlTickerInSec,
	})
	if err != nil {
		return nil, fmt.Errorf("cacher: %w", err)
	}
	return &Cache{local: local, bus: b, log: log}, nil
}

// Get reads key and returns its value as T. A miss, a nil cache and a value of
// another type all return T's zero value and false; a type mismatch is logged,
// since it means two callers share a key for different things.
func Get[T any](ctx context.Context, c *Cache, key string) (T, bool) {
	var zero T
	if c == nil {
		return zero, false
	}
	value, ok := c.local.Get(key)
	if !ok {
		return zero, false
	}
	typed, ok := value.(T)
	if !ok {
		c.log.Warn(ctx, "cache type mismatch", "key", key)
		return zero, false
	}
	return typed, true
}

// Read returns the value of key, or loads it and keeps it for ttl (use a tier
// from const.go). Every reader gets a copy of its own, so changing it changes
// nothing in the cache; the copy is shallow, so do not change what its fields
// point to. A failed load is not kept.
func Read[T any](
	ctx context.Context,
	c *Cache,
	key string,
	ttl time.Duration,
	load func() (*T, error),
) (*T, error) {
	if value, ok := Get[T](ctx, c, key); ok {
		return &value, nil
	}
	value, err := load()
	if err != nil {
		return nil, err
	}
	c.Set(ctx, key, *value, ttl)
	return value, nil
}

// Set stores value on this instance for ttl (use a tier from const.go). It
// returns false when the cache dropped the write, which is allowed: the next
// read is a miss.
func (c *Cache) Set(ctx context.Context, key string, value any, ttl time.Duration) bool {
	if !c.local.SetWithTTL(key, value, 1, ttl) {
		c.log.Warn(ctx, "cache set dropped", "key", key)
		return false
	}
	return true
}

// Invalidate drops key here and on every other instance. Call it after the
// store has changed. If the message cannot be sent, the other instances keep
// the old value until its TTL ends; the failure is logged.
func (c *Cache) Invalidate(ctx context.Context, key string) {
	c.local.Del(key)
	c.publish(ctx, key)
}

// InvalidateAll empties the cache here and on every other instance.
func (c *Cache) InvalidateAll(ctx context.Context) {
	c.local.Clear()
	c.publish(ctx, clearAllSignal)
}

func (c *Cache) publish(ctx context.Context, msg string) {
	// the store has changed, whoever still waits for the answer
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), publishTimeout)
	defer cancel()
	if err := c.bus.Publish(ctx, msg); err != nil {
		c.log.Error(ctx, "cache invalidation not sent", "msg", msg, "error", err.Error())
	}
}

// Listen applies the invalidations sent by every instance, this one included,
// until ctx is done or Close is called. It returns an error only when it
// cannot subscribe; once subscribed, Redis reconnects on its own.
func (c *Cache) Listen(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.stopListen = cancel
	c.listening.Add(1)
	c.mu.Unlock()
	defer c.listening.Done()

	msgs, err := c.bus.Subscribe(ctx)
	if err != nil {
		return fmt.Errorf("cacher: subscribe: %w", err)
	}
	c.log.Info(ctx, "cache invalidation listener started")

	for msg := range msgs {
		if msg == clearAllSignal {
			c.local.Clear()
			continue
		}
		c.local.Del(msg)
	}
	return nil
}

// Close stops the listener, waits for it, and frees the cache. Reads after
// Close are misses.
func (c *Cache) Close() {
	c.mu.Lock()
	c.closed = true
	if c.stopListen != nil {
		c.stopListen()
	}
	c.mu.Unlock()

	c.listening.Wait()
	c.local.Close()
}
