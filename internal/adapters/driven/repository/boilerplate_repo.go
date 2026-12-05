package repository

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

type BoilerplateRepository struct {
	db *registry.DBRegistry
}

func NewBoilerplateRepository(db *registry.DBRegistry) *BoilerplateRepository {
	return &BoilerplateRepository{
		db: db,
	}
}

func (hc *BoilerplateRepository) Name() string { return "REPOSITORY" }

func (hc *BoilerplateRepository) Check(ctx context.Context) error {
	if err := hc.db.GetPostgres().PingContext(ctx); err != nil {
		return err
	}

	if err := hc.db.GetRedisClient().Ping(ctx).Err(); err != nil {
		return err
	}

	return nil
}
