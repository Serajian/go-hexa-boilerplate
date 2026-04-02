package repository

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/infrastructure/registry"
)

type HcAdapter struct {
	db *registry.DBRegistry
}

func NewHcAdapter(db *registry.DBRegistry) *HcAdapter {
	return &HcAdapter{
		db: db,
	}
}

func (hc *HcAdapter) Name() string { return "REPOSITORY" }

func (hc *HcAdapter) Check(ctx context.Context) error {
	if err := hc.db.GetPostgres().PingContext(ctx); err != nil {
		return err
	}

	if err := hc.db.GetRedisClient().Ping(ctx).Err(); err != nil {
		return err
	}

	return nil
}
