package ratelimiter

import "time"

// Defaults of the per-IP, in-process limiter.
const (
	LocalRate        = 2 // tokens per second
	LocalBurst       = 4
	LocalIdleTTL     = 10 * time.Minute
	LocalCleanupTick = time.Minute
)

// Defaults of the per-IP limiter the instances share in Redis. The limit is the
// in-process one's, so a client meets the same limit while Redis is down.
const (
	SharedRate    = LocalRate // requests per SharedPeriod
	SharedPeriod  = time.Second
	SharedBurst   = LocalBurst
	sharedTimeout = 200 * time.Millisecond // how long a request waits for Redis
)
