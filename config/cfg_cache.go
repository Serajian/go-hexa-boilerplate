package config

import (
	"fmt"
	"time"
)

type CacheConfig struct {
	NumCounters int64
	MaxCost     int64
	BufferItems int64
	TTLTickers  int64
}

func initCacheConfig() *CacheConfig {
	return &CacheConfig{
		NumCounters: 5_000_000,
		MaxCost:     100 * 1024 * 1024, // 100MB
		BufferItems: 64,
		TTLTickers:  int64((5 * time.Second).Seconds()),
	}
}

func (c *CacheConfig) Key(namespace, kind, value string) string {
	return fmt.Sprintf("CACHE:%s:%s:%s", namespace, kind, value)
}

func (c *CacheConfig) HighTTL() time.Duration {
	return time.Hour * 24
}

func (c *CacheConfig) MediumTTL() time.Duration {
	return time.Hour * 8
}

func (c *CacheConfig) LowTTL() time.Duration {
	return time.Hour * 1
}

func (c *CacheConfig) ShortTTL() time.Duration {
	return time.Minute * 8
}
