package cacheutil

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
)

// TestMain initializes the zerolog singleton; the Get type-mismatch path calls
// logger.From(ctx).Warn and panics without it.
func TestMain(m *testing.M) {
	logger.Init(logger.DefaultConfig())
	os.Exit(m.Run())
}

// fakeCacher is a minimal in-memory Cacher stub recording the arguments it
// receives so tests can assert the generic wrappers forward correctly.
type fakeCacher struct {
	store map[string]any

	setWithTTLCalls     int
	setWithCostTTLCalls int
	deleteCalls         int
	clearCalls          int

	lastKey  string
	lastTTL  time.Duration
	lastCost int64

	setReturn bool
}

func newFakeCacher() *fakeCacher {
	return &fakeCacher{store: map[string]any{}, setReturn: true}
}

func (f *fakeCacher) SetWithTTL(_ context.Context, key string, value any, ttl time.Duration) bool {
	f.setWithTTLCalls++
	f.lastKey = key
	f.lastTTL = ttl
	f.store[key] = value
	return f.setReturn
}

func (f *fakeCacher) SetWithCostTTL(
	_ context.Context,
	key string,
	value any,
	cost int64,
	ttl time.Duration,
) bool {
	f.setWithCostTTLCalls++
	f.lastKey = key
	f.lastCost = cost
	f.lastTTL = ttl
	f.store[key] = value
	return f.setReturn
}

func (f *fakeCacher) Get(_ context.Context, key string) (any, bool) {
	v, ok := f.store[key]
	return v, ok
}

func (f *fakeCacher) Delete(_ context.Context, key string) {
	f.deleteCalls++
	f.lastKey = key
	delete(f.store, key)
}

func (f *fakeCacher) Clear(_ context.Context) {
	f.clearCalls++
	f.store = map[string]any{}
}

func (f *fakeCacher) Close(_ context.Context) {}

func TestSet(t *testing.T) {
	ctx := context.Background()

	t.Run("forwards key, value and ttl", func(t *testing.T) {
		c := newFakeCacher()
		ok := Set(ctx, c, "k", 42, time.Minute)
		if !ok {
			t.Fatalf("Set() = false, want true")
		}
		if c.setWithTTLCalls != 1 {
			t.Errorf("SetWithTTL calls = %d, want 1", c.setWithTTLCalls)
		}
		if c.lastKey != "k" || c.lastTTL != time.Minute {
			t.Errorf("forwarded key=%q ttl=%v, want %q %v", c.lastKey, c.lastTTL, "k", time.Minute)
		}
		if c.store["k"] != 42 {
			t.Errorf("stored value = %v, want 42", c.store["k"])
		}
	})

	t.Run("propagates cacher false", func(t *testing.T) {
		c := newFakeCacher()
		c.setReturn = false
		if Set(ctx, c, "k", "v", time.Second) {
			t.Errorf("Set() = true, want false when cacher returns false")
		}
	})

	t.Run("nil cacher returns false and does nothing", func(t *testing.T) {
		if Set(ctx, nil, "k", 1, time.Second) {
			t.Errorf("Set() = true, want false for nil cacher")
		}
	})
}

func TestSetWithCost(t *testing.T) {
	ctx := context.Background()

	t.Run("forwards cost and ttl", func(t *testing.T) {
		c := newFakeCacher()
		ok := SetWithCost(ctx, c, "k", "v", 7, time.Hour)
		if !ok {
			t.Fatalf("SetWithCost() = false, want true")
		}
		if c.setWithCostTTLCalls != 1 {
			t.Errorf("SetWithCostTTL calls = %d, want 1", c.setWithCostTTLCalls)
		}
		if c.lastCost != 7 || c.lastTTL != time.Hour || c.lastKey != "k" {
			t.Errorf(
				"forwarded key=%q cost=%d ttl=%v, want k 7 %v",
				c.lastKey,
				c.lastCost,
				c.lastTTL,
				time.Hour,
			)
		}
	})

	t.Run("nil cacher returns false", func(t *testing.T) {
		if SetWithCost(ctx, nil, "k", "v", 1, time.Second) {
			t.Errorf("SetWithCost() = true, want false for nil cacher")
		}
	})
}

func TestGet(t *testing.T) {
	ctx := context.Background()

	t.Run("hit returns typed value", func(t *testing.T) {
		c := newFakeCacher()
		c.store["k"] = 99
		got, ok := Get[int](ctx, c, "k")
		if !ok || got != 99 {
			t.Errorf("Get() = (%v, %v), want (99, true)", got, ok)
		}
	})

	t.Run("miss returns zero value and false", func(t *testing.T) {
		c := newFakeCacher()
		got, ok := Get[int](ctx, c, "absent")
		if ok || got != 0 {
			t.Errorf("Get() = (%v, %v), want (0, false)", got, ok)
		}
	})

	t.Run("type mismatch returns zero value and false", func(t *testing.T) {
		c := newFakeCacher()
		c.store["k"] = "a string, not an int"
		got, ok := Get[int](ctx, c, "k")
		if ok || got != 0 {
			t.Errorf("Get() = (%v, %v), want (0, false) on type mismatch", got, ok)
		}
	})

	t.Run("nil cacher returns zero value and false", func(t *testing.T) {
		got, ok := Get[string](ctx, nil, "k")
		if ok || got != "" {
			t.Errorf("Get() = (%q, %v), want (\"\", false) for nil cacher", got, ok)
		}
	})
}

func TestDelete(t *testing.T) {
	ctx := context.Background()

	t.Run("forwards key", func(t *testing.T) {
		c := newFakeCacher()
		c.store["k"] = 1
		Delete(ctx, c, "k")
		if c.deleteCalls != 1 || c.lastKey != "k" {
			t.Errorf("Delete forwarded calls=%d key=%q, want 1 %q", c.deleteCalls, c.lastKey, "k")
		}
		if _, ok := c.store["k"]; ok {
			t.Errorf("key still present after Delete")
		}
	})

	t.Run("nil cacher is a no-op", func(t *testing.T) {
		// Must not panic.
		Delete(ctx, nil, "k")
	})
}
