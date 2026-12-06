package cacher

import "time"

// Ristretto tuning.
const (
	// The most entries one instance holds, whatever their size: lower it to
	// cache large values.
	maxEntries     int64 = 100_000
	numCounters    int64 = 10 * maxEntries // what ristretto advises
	bufferItems    int64 = 64
	ttlTickerInSec int64 = 5
)

// TTL tiers for cached values. Every value gets one: an instance that misses an
// invalidation message keeps the old value until its TTL ends.
const (
	HighTTL   = 24 * time.Hour
	MediumTTL = 8 * time.Hour
	LowTTL    = time.Hour
	ShortTTL  = 8 * time.Minute
)

// The Redis channel the instances invalidate each other's entries through, and
// the message that empties the whole cache.
const (
	invalidationChannel = "CACHE:INVALIDATION_KEY"
	clearAllSignal      = "CACHE:CLEAR_ALL_SIGNAL"
)

// How long a write waits for Redis to take its invalidation message.
const publishTimeout = time.Second
