package cacheutil

import (
	"context"
	"encoding/json"
	"time"
)

type BytesCache interface {
	Get(ctx context.Context, namespace, queryID string, id int) ([]byte, bool)
	Set(ctx context.Context, namespace, queryID string, id int, value []byte)
	SetWithTTL(
		ctx context.Context,
		namespace, queryID string,
		id int,
		value []byte,
		ttl time.Duration,
	)
	Del(ctx context.Context, namespace, queryID string, id int)
}

func GetJSON[T any](
	ctx context.Context,
	cache BytesCache,
	namespace, queryID string,
	id int,
) (*T, bool) {
	b, ok := cache.Get(ctx, namespace, queryID, id)
	if !ok || len(b) == 0 {
		return nil, false
	}

	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		// دیتا خراب بود → پاک کن
		cache.Del(ctx, namespace, queryID, id)
		return nil, false
	}

	return &v, true
}

func SetJSON[T any](
	ctx context.Context,
	cache BytesCache,
	namespace, queryID string,
	id int,
	value *T,
) bool {
	b, err := json.Marshal(value)
	if err != nil {
		return false
	}
	cache.Set(ctx, namespace, queryID, id, b)
	return true
}

func SetJSONWithTTL[T any](
	ctx context.Context,
	cache BytesCache,
	namespace, queryID string,
	id int,
	value *T,
	ttl time.Duration,
) bool {
	b, err := json.Marshal(value)
	if err != nil {
		return false
	}
	cache.SetWithTTL(ctx, namespace, queryID, id, b, ttl)
	return true
}
