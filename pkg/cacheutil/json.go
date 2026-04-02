package cacheutil

import (
	"context"
	"encoding/json"
	"time"
)

type BytesCache interface {
	ClearAll(ctx context.Context) error
	Set(ctx context.Context, key string, value []byte)
	SetWithTTL(ctx context.Context, key string, value []byte, ttl time.Duration)
	Get(ctx context.Context, key string) ([]byte, bool)
	Del(ctx context.Context, key string)
}

func GetJSON[T any](
	ctx context.Context,
	cache BytesCache,
	key string,
) (*T, bool) {
	b, ok := cache.Get(ctx, key)
	if !ok || len(b) == 0 {
		return nil, false
	}

	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		cache.Del(ctx, key)
		return nil, false
	}

	return &v, true
}

func SetJSON[T any](
	ctx context.Context,
	cache BytesCache,
	key string,
	value *T,
) bool {
	b, err := json.Marshal(value)
	if err != nil {
		return false
	}
	cache.Set(ctx, key, b)

	return true
}

func SetJSONWithTTL[T any](
	ctx context.Context,
	cache BytesCache,
	key string,
	value *T,
	ttl time.Duration,
) bool {
	b, err := json.Marshal(value)
	if err != nil {
		return false
	}
	cache.SetWithTTL(ctx, key, b, ttl)

	return true
}

func Delete(
	ctx context.Context,
	cache BytesCache,
	key string,
) {
	cache.Del(ctx, key)
}

func ClearAll(ctx context.Context, cache BytesCache) error {
	return cache.ClearAll(ctx)
}
