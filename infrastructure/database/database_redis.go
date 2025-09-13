package database

import (
	"context"
	"fmt"

	"boilerplate/config"
	"boilerplate/pkg/logger"

	"github.com/go-redis/redis/v8"
)

// RedisConfig holds configuration settings for a Redis connection.
type RedisConfig struct {
	Host     string
	Port     int
	Password string
}

// RedisAdapter is an adapter for interacting with a Redis database.
// It implements the ports.Database interface for Redis-specific operations.
type RedisAdapter struct {
	Client *redis.Client
	Config *RedisConfig
}

// Connect establishes a new Redis connection.
func (r *RedisAdapter) Connect(ctx context.Context) error {
	traceID := config.GetTraceID(ctx)

	r.Client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", r.Config.Host, r.Config.Port),
		Password: r.Config.Password,
		DB:       0,
	})

	_, err := r.Client.Ping(ctx).Result()
	if err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.GetLogger().Info(&logger.Log{
		Event:      "redis connected",
		Error:      nil,
		TraceID:    traceID,
		Additional: nil,
	})

	return nil
}

// RunMigrations is not applicable to Redis but satisfies the interface.
func (r *RedisAdapter) RunMigrations(ctx context.Context) error {
	traceID := config.GetTraceID(ctx)

	logger.GetLogger().Info(&logger.Log{
		Event:      "redis migration file",
		Error:      nil,
		TraceID:    traceID,
		Additional: map[string]interface{}{"msg": "no migration files need for redis"},
	})

	return nil
}

// Close closes the Redis connection.
func (r *RedisAdapter) Close(ctx context.Context) error {
	traceID := config.GetTraceID(ctx)

	logger.GetLogger().Warn(&logger.Log{
		Event:      "redis closed",
		Error:      nil,
		TraceID:    traceID,
		Additional: nil,
	})

	return r.Client.Close()
}

// Ping tests the Redis connection.
func (r *RedisAdapter) Ping(ctx context.Context) error {
	_, err := r.Client.Ping(ctx).Result()
	return err
}
