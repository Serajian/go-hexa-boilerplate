package ratelimiter

import "time"

// Defaults of the per-IP, in-process limiter.
const (
	LocalRate        = 2 // tokens per second
	LocalBurst       = 4
	LocalIdleTTL     = 10 * time.Minute
	LocalCleanupTick = time.Minute
)
