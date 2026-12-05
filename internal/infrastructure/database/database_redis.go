package database

import (
	"context"
	"fmt"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
	"github.com/redis/go-redis/v9"
)

// RedisConfig holds configuration settings for a Redis connection.
type RedisConfig struct {
	Host     string
	Port     int
	Password string
}

// Redis is an adapter for interacting with a Redis database.
// It implements the ports.Database interface for Redis-specific operations.
type Redis struct {
	Client *redis.Client
	Config *RedisConfig
}

// Connect establishes a new Redis connection.
func (r *Redis) Connect(ctx context.Context) error {
	r.Client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", r.Config.Host, r.Config.Port),
		Password: r.Config.Password,
		DB:       0,
	})

	if err := r.Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.From(ctx).Info("connected redis")

	return nil
}

// RunMigrations is not applicable to Redis but satisfies the interface.
func (r *Redis) RunMigrations(_ context.Context) error {
	return nil
}

// Close closes the Redis connection.
func (r *Redis) Close(ctx context.Context) error {
	logger.From(ctx).Warn("closing redis connection")

	return r.Client.Close()
}

// Ping tests the Redis connection.
func (r *Redis) Ping(ctx context.Context) error {
	logger.From(ctx).Info("pinging redis")

	return r.Client.Ping(ctx).Err()
}

var _ infrastructure.Database = (*Redis)(nil)
