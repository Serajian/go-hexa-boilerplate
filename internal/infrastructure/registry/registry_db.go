package registry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/database"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/redis/go-redis/v9"
)

// DBRegistry owns the databases listed in config: it opens them at start-up
// and closes them at shutdown.
type DBRegistry struct {
	postgres *database.Postgres
	redis    *database.Redis
	log      *logger.Logger
}

// store is what the registry needs from every database to open and close it.
type store interface {
	Connect(ctx context.Context) error
	RunMigrations(ctx context.Context) error
	Ping(ctx context.Context) error
	Close(ctx context.Context) error
}

// NewDBRegistry connects, migrates and pings every database in cfgs.
func NewDBRegistry(
	ctx context.Context,
	cfgs []config.DatabaseConfig,
	log *logger.Logger,
) (*DBRegistry, error) {
	log.Info(ctx, "Initializing database registry")

	r := &DBRegistry{log: log}
	for _, dbCFG := range cfgs {
		var db store
		switch dbCFG.Typ {
		case "postgres":
			r.postgres = &database.Postgres{
				Log: log,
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
				Log: log,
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
		log.Info(ctx, "db registered successfully", "type", dbCFG.Typ)
	}

	log.Info(ctx, "all db initialized")
	return r, nil
}

// Postgres returns the Postgres client, or an error when config has none.
// Call it while wiring, not per request.
func (r *DBRegistry) Postgres() (*sql.DB, error) {
	if r.postgres == nil {
		return nil, errors.New("db registry: postgres is not configured")
	}
	return r.postgres.DB, nil
}

// Redis returns the Redis client, or an error when config has none. Call it
// while wiring, not per request.
func (r *DBRegistry) Redis() (*redis.Client, error) {
	if r.redis == nil {
		return nil, errors.New("db registry: redis is not configured")
	}
	return r.redis.Client, nil
}

// CloseAll closes every opened database.
func (r *DBRegistry) CloseAll(ctx context.Context) error {
	r.log.Warn(ctx, "closing all databases")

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
