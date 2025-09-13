package db

import (
	"context"

	"boilerplate/infrastructure/registry"
	"boilerplate/internal/ports"
)

type RedisHealth struct {
	DB *registry.DBRegistry
}

func NewRedisHealth(db *registry.DBRegistry) *RedisHealth {
	return &RedisHealth{DB: db}
}

func (r *RedisHealth) Name() string { return "redis" }

func (r *RedisHealth) Check(ctx context.Context) error {
	return r.DB.GetRedisClient().Ping(ctx).Err()
}

var _ ports.HealthChecker = (*RedisHealth)(nil)
