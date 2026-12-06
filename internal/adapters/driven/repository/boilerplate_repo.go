package repository

import (
	"context"
	"database/sql"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"

	"github.com/redis/go-redis/v9"
)

type BoilerplateRepository struct {
	pg  *sql.DB
	rdb *redis.Client
}

func NewBoilerplateRepository(db *registry.DBRegistry) (*BoilerplateRepository, error) {
	pg, err := db.Postgres()
	if err != nil {
		return nil, err
	}
	rdb, err := db.Redis()
	if err != nil {
		return nil, err
	}
	return &BoilerplateRepository{pg: pg, rdb: rdb}, nil
}

func (hc *BoilerplateRepository) Name() string { return "REPOSITORY" }

func (hc *BoilerplateRepository) Check(ctx context.Context) error {
	if err := hc.pg.PingContext(ctx); err != nil {
		return err
	}

	if err := hc.rdb.Ping(ctx).Err(); err != nil {
		return err
	}

	return nil
}
