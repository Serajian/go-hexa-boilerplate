package cacher

import "time"

// Ristretto tuning.
const (
	numCounters    int64 = 5_000_000
	maxCost        int64 = 100 * 1024 * 1024 // 100MB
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
