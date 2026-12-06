package cacher

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
)

// pod builds one instance's cache on bus.
func pod(t *testing.T, bus *fakeBus) *Cache {
	t.Helper()
	c, err := newCache(bus, logger.Nop())
	if err != nil {
		t.Fatalf("newCache() error = %v", err)
	}
	t.Cleanup(c.Close)
	return c
}

// listen runs c.Listen until the test ends and returns once it is subscribed.
func listen(t *testing.T, c *Cache, bus *fakeBus) {
	t.Helper()
	go func() { _ = c.Listen(context.Background()) }()
	<-bus.subscribed
}

func put(t *testing.T, c *Cache, key string, value any) {
	t.Helper()
	if !c.Set(context.Background(), key, value, time.Minute) {
		t.Fatalf("Set(%q) = false", key)
	}
	c.local.Wait() // ristretto applies writes asynchronously
}

func has(c *Cache, key string) bool {
	_, ok := Get[any](context.Background(), c, key)
	return ok
}

func TestGetReturnsTheStoredValueAsItsType(t *testing.T) {
	c := pod(t, newFakeBus())
	put(t, c, "k", 99)

	got, ok := Get[int](context.Background(), c, "k")
	if !ok || got != 99 {
		t.Errorf("Get[int](k) = (%v, %v), want (99, true)", got, ok)
	}
}

func TestGetReportsAMissAsZeroAndFalse(t *testing.T) {
	c := pod(t, newFakeBus())

	got, ok := Get[int](context.Background(), c, "absent")
	if ok || got != 0 {
		t.Errorf("Get[int](absent) = (%v, %v), want (0, false)", got, ok)
	}
}

func TestGetReportsAValueOfAnotherTypeAsAMiss(t *testing.T) {
	c := pod(t, newFakeBus())
	put(t, c, "k", "a string, not an int")

	got, ok := Get[int](context.Background(), c, "k")
	if ok || got != 0 {
		t.Errorf("Get[int](k) = (%v, %v), want (0, false) on a type mismatch", got, ok)
	}
}

func TestGetOnANilCacheIsAMiss(t *testing.T) {
	got, ok := Get[string](context.Background(), nil, "k")
	if ok || got != "" {
		t.Errorf("Get[string] on nil cache = (%q, %v), want (\"\", false)", got, ok)
	}
}

// thing is what the tests of Read cache.
type thing struct{ name string }

// readThing reads k, whose stored value is a thing named stored.
func readThing(t *testing.T, c *Cache) (got *thing, loaded bool) {
	t.Helper()
	got, err := Read(context.Background(), c, "k", time.Minute, func() (*thing, error) {
		loaded = true
		return &thing{name: "stored"}, nil
	})
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	c.local.Wait() // ristretto applies writes asynchronously
	return got, loaded
}

func TestReadLoadsAValueOnce(t *testing.T) {
	c := pod(t, newFakeBus())

	for i, wantLoaded := range []bool{true, false, false} {
		got, loaded := readThing(t, c)
		if got.name != "stored" || loaded != wantLoaded {
			t.Errorf("read %d = %q, loaded %v; want stored, loaded %v",
				i+1, got.name, loaded, wantLoaded)
		}
	}
}

func TestAChangeToAValueReadStaysOutOfTheCache(t *testing.T) {
	c := pod(t, newFakeBus())

	for i := range 3 { // the first is loaded, the others come from the cache
		got, _ := readThing(t, c)
		if got.name != "stored" {
			t.Errorf("read %d = %q, want stored", i+1, got.name)
		}
		got.name = "changed by the reader"
	}
}

func TestReadKeepsNothingOfAFailedLoad(t *testing.T) {
	c := pod(t, newFakeBus())
	failed := errors.New("database down")

	_, err := Read(context.Background(), c, "k", time.Minute, func() (*thing, error) {
		return nil, failed
	})

	if !errors.Is(err, failed) {
		t.Errorf("Read() = %v, want %v", err, failed)
	}
	if _, loaded := readThing(t, c); !loaded {
		t.Error("the read after a failed one was not loaded")
	}
}

func TestTheCacheHoldsNoMoreThanMaxEntries(t *testing.T) {
	const written = int(maxEntries) + 10_000
	c := pod(t, newFakeBus())
	for i := range written {
		if !c.Set(context.Background(), strconv.Itoa(i), i, time.Minute) {
			t.Fatalf("Set(%d) = false", i)
		}
		if i%1000 == 0 {
			c.local.Wait() // before ristretto's buffer is full and drops writes
		}
	}
	c.local.Wait()

	kept := 0
	for i := range written {
		if has(c, strconv.Itoa(i)) {
			kept++
		}
	}
	if kept != int(maxEntries) {
		t.Errorf("wrote %d entries, the cache holds %d, want %d", written, kept, maxEntries)
	}
}

func TestInvalidateDropsTheKeyOnEveryInstance(t *testing.T) {
	bus := newFakeBus()
	a, b := pod(t, bus), pod(t, bus)
	listen(t, b, bus)
	put(t, a, "k", 1)
	put(t, b, "k", 1)
	put(t, b, "other", 1)

	a.Invalidate(context.Background(), "k")
	_ = bus.Publish(context.Background(), "sync") // returns once b handled "k"

	if has(a, "k") {
		t.Error("the instance that invalidated still has k")
	}
	if has(b, "k") {
		t.Error("another instance still has k after Invalidate")
	}
	if !has(b, "other") {
		t.Error("Invalidate(k) dropped another key too")
	}
}

func TestInvalidateReachesTheOtherInstancesAfterItsRequestIsCancelled(t *testing.T) {
	bus := newFakeBus()
	a, b := pod(t, bus), pod(t, bus)
	listen(t, b, bus)
	put(t, b, "k", 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	a.Invalidate(ctx, "k")
	_ = bus.Publish(context.Background(), "sync") // returns once b handled "k"

	if has(b, "k") {
		t.Error("another instance still has k")
	}
}

// deadlineBus keeps the deadline its last message was sent with.
type deadlineBus struct {
	*fakeBus
	deadline time.Time
}

func (b *deadlineBus) Publish(ctx context.Context, _ string) error {
	b.deadline, _ = ctx.Deadline()
	return nil
}

func TestInvalidateDoesNotWaitLongForTheBus(t *testing.T) {
	bus := &deadlineBus{fakeBus: newFakeBus()}
	c, err := newCache(bus, logger.Nop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)

	start := time.Now()
	c.Invalidate(context.Background(), "k")

	if got := bus.deadline.Sub(start); got <= 0 || got > 2*time.Second {
		t.Errorf("the message may take %v, want at most 2s", got)
	}
}

func TestInvalidateAllClearsEveryInstance(t *testing.T) {
	bus := newFakeBus()
	a, b := pod(t, bus), pod(t, bus)
	listen(t, b, bus)
	put(t, a, "k", 1)
	put(t, b, "k", 1)

	a.InvalidateAll(context.Background())
	_ = bus.Publish(context.Background(), "sync")

	if has(a, "k") || has(b, "k") {
		t.Errorf("after InvalidateAll: a has k = %v, b has k = %v, want false, false",
			has(a, "k"), has(b, "k"))
	}
}

func TestListenReturnsWhenItsContextIsCancelled(t *testing.T) {
	bus := newFakeBus()
	c := pod(t, bus)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- c.Listen(ctx) }()
	<-bus.subscribed

	cancel()
	if err := <-done; err != nil {
		t.Errorf("Listen() after cancel = %v, want nil", err)
	}
}

func TestCloseStopsTheListener(t *testing.T) {
	bus := newFakeBus()
	c, err := newCache(bus, logger.Nop())
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error)
	go func() { done <- c.Listen(context.Background()) }()
	<-bus.subscribed

	c.Close()
	if err := <-done; err != nil {
		t.Errorf("Listen() after Close = %v, want nil", err)
	}
}

func TestListenReportsAFailedSubscription(t *testing.T) {
	bus := newFakeBus()
	bus.err = errors.New("redis down")
	c := pod(t, bus)

	if err := c.Listen(context.Background()); !errors.Is(err, bus.err) {
		t.Errorf("Listen() = %v, want %v", err, bus.err)
	}
}
