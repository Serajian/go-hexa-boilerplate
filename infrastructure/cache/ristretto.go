package cache

import (
	"context"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"

	"github.com/dgraph-io/ristretto/v2"
)

type Ristretto struct {
	Cache *ristretto.Cache[string, []byte]
}

func NewRistretto() (*Ristretto, error) {
	cfg := &ristretto.Config[string, []byte]{
		NumCounters:            5_000_000,
		MaxCost:                100 * 1024 * 1024, // 100MB
		BufferItems:            64,
		TtlTickerDurationInSec: int64((5 * time.Second).Seconds()),
		Cost:                   func(value []byte) int64 { return int64(len(value)) },
	}

	c, err := ristretto.NewCache(cfg)
	if err != nil {
		return nil, err
	}
	return &Ristretto{Cache: c}, nil
}

func (r *Ristretto) Close(ctx context.Context) {
	if r.Cache != nil {
		r.Cache.Close()
	}
	logger.From(ctx).Warn("cache closed")
}

var _ infrastructure.Cache = (*Ristretto)(nil)
