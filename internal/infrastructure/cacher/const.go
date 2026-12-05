package cacher

import "time"

// Ristretto tuning.
const (
	numCounters    int64 = 5_000_000
	maxCost        int64 = 100 * 1024 * 1024 // 100MB
	bufferItems    int64 = 64
	ttlTickerInSec int64 = 5
)

// TTL tiers for cached values.
const (
	HighTTL   = 24 * time.Hour
	MediumTTL = 8 * time.Hour
	LowTTL    = time.Hour
	ShortTTL  = 8 * time.Minute
)

// Redis keys of the cross-instance invalidation channel.
const (
	InvalidationChannel = "CACHE:INVALIDATION_KEY"
	ClearAllSignal      = "CACHE:CLEAR_ALL_SIGNAL"
	DataKeyPattern      = "CACHE:*"
)
