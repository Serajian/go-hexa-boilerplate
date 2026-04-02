package config

import (
	"strings"
	"time"
)

type CacheConfig struct {
	TTL TtlCacheConfig
}

type TtlCacheConfig struct {
	SoLong time.Duration
	Long   time.Duration
	Short  time.Duration
}

func (c *CacheConfig) Key(parts ...string) string {
	sep := Keys().Cache.Separator
	return strings.Join(parts, sep)
}

func initCacheConfig() *CacheConfig {
	return &CacheConfig{TTL: TtlCacheConfig{
		SoLong: time.Hour * 8,
		Long:   time.Hour * 1,
		Short:  time.Minute * 8,
	}}
}
