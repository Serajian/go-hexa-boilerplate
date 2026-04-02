package config

import "time"

type RateLimiterConfig struct {
	Local  LocalRateLimiterConfig
	Shared SharedRateLimiterConfig
}

type LocalRateLimiterConfig struct {
	Rate        float64
	Burst       int
	IdleTTL     time.Duration
	CleanupTick time.Duration
}

type SharedRateLimiterConfig struct {
	OTPEmailSendPerIP    RateLimitRule
	OTPEmailSendPerEmail RateLimitRule
	OTPVerifyPerEmail    RateLimitRule
}

// RateLimitRule defines a rate-limiting policy.
// It controls how many requests are allowed within a time window
// and how much short-term burst traffic is tolerated.
//
// Name is a human-readable identifier used for logging, metrics, and debugging.
// Rate is the number of requests allowed during Period.
// Period is the time window over which Rate is applied.
// Burst is the maximum number of requests that may be allowed at once
// before refill over time is required.
type RateLimitRule struct {
	Name   string
	Rate   int
	Period time.Duration
	Burst  int
}

func initRateLimiterCfg() *RateLimiterConfig {
	return &RateLimiterConfig{
		Local: LocalRateLimiterConfig{
			Rate:        2,
			Burst:       4,
			IdleTTL:     time.Minute * 10,
			CleanupTick: time.Minute * 1,
		},
		Shared: SharedRateLimiterConfig{
			OTPEmailSendPerIP: RateLimitRule{
				Name:   "otp_send_per_ip",
				Rate:   1,
				Period: 5 * time.Minute,
				Burst:  1,
			},
			OTPEmailSendPerEmail: RateLimitRule{
				Name:   "otp_send_per_email",
				Rate:   1,
				Period: 2 * time.Minute,
				Burst:  1,
			},
			OTPVerifyPerEmail: RateLimitRule{
				Name:   "otp_verify_per_email",
				Rate:   1,
				Period: 1 * time.Minute,
				Burst:  2,
			},
		},
	}
}
