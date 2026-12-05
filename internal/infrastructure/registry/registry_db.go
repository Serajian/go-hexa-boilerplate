package registry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/database"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
	"github.com/redis/go-redis/v9"
)

// DBRegistry owns the databases listed in config: it opens them at start-up
// and closes them at shutdown.
type DBRegistry struct {
	postgres *database.Postgres
	redis    *database.Redis
}

// store is what the registry needs from every database to open and close it.
type store interface {
	Connect(ctx context.Context) error
	RunMigrations(ctx context.Context) error
	Ping(ctx context.Context) error
	Close(ctx context.Context) error
}

// NewDBRegistry connects, migrates and pings every database in config.
func NewDBRegistry(ctx context.Context) (*DBRegistry, error) {
	logger.From(ctx).Info("Initializing database registry")

	r := &DBRegistry{}
	for _, dbCFG := range config.Databases() {
		var db store
		switch dbCFG.Typ {
		case "postgres":
			r.postgres = &database.Postgres{
				Config: &database.PostgresConfig{
					Host:     dbCFG.Host,
					Port:     dbCFG.Port,
					User:     dbCFG.User,
					Password: dbCFG.Password,
					Name:     dbCFG.Name,
					SSL:      dbCFG.SSL,
				},
			}
			db = r.postgres
		case "redis":
			r.redis = &database.Redis{
				Config: &database.RedisConfig{
					Host:     dbCFG.Host,
					Port:     dbCFG.Port,
					Password: dbCFG.Password,
				},
			}
			db = r.redis
		default:
			return nil, fmt.Errorf("unsupported database type: %s", dbCFG.Typ)
		}
		if err := db.Connect(ctx); err != nil {
			return nil, fmt.Errorf("failed to connect database: %s : %w", dbCFG.Typ, err)
		}
		if err := db.RunMigrations(ctx); err != nil {
			return nil, fmt.Errorf("failed to run database migrations: %w", err)
		}
		if err := db.Ping(ctx); err != nil {
			return nil, fmt.Errorf("failed to ping database: %s : %w", dbCFG.Typ, err)
		}
		logger.From(ctx).Info("db registered successfully", "type", dbCFG.Typ)
	}

	logger.From(ctx).Info("all db initialized")
	return r, nil
}

// GetPostgres returns the Postgres client; Postgres must be in config.
func (r *DBRegistry) GetPostgres() *sql.DB {
	if r.postgres == nil {
		logger.From(context.Background()).Fatal("get postgres", "err", "postgres is not configured")
	}
	return r.postgres.DB
}

// GetRedisClient returns the Redis client; Redis must be in config.
func (r *DBRegistry) GetRedisClient() *redis.Client {
	if r.redis == nil {
		logger.From(context.Background()).Fatal("get redis", "err", "redis is not configured")
	}
	return r.redis.Client
}

// CloseAll closes every opened database.
func (r *DBRegistry) CloseAll(ctx context.Context) error {
	logger.From(ctx).Warn("closing all databases")

	var errs []error
	if r.postgres != nil {
		errs = append(errs, r.postgres.Close(ctx))
	}
	if r.redis != nil {
		errs = append(errs, r.redis.Close(ctx))
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("close databases: %w", err)
	}
	return nil
}
