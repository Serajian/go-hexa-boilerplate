package db

import (
	"context"

	"boilerplate/infrastructure/registry"
	"boilerplate/internal/ports"
)

type PostgresHealth struct {
	DB *registry.DBRegistry
}

func NewPostgresHealth(db *registry.DBRegistry) *PostgresHealth {
	return &PostgresHealth{DB: db}
}

func (p *PostgresHealth) Name() string {
	return "postgres"
}

func (p *PostgresHealth) Check(ctx context.Context) error {
	return p.DB.GetPostgres().PingContext(ctx)
}

var _ ports.HealthChecker = (*PostgresHealth)(nil)
