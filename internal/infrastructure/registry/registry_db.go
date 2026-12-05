package registry

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/database"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
	"github.com/redis/go-redis/v9"
)

// DBRegistry manages a collection of database adapters and their connections.
// It maintains a map of database instances and a trace ID for logging purposes.
type DBRegistry struct {
	databases map[string]infrastructure.Database
}

// NewDBRegistry creates a new DB and registers all dbPO adapters.
func NewDBRegistry(ctx context.Context) (*DBRegistry, error) {
	logger.From(ctx).Info("Initializing database registry")

	dbRegistry := &DBRegistry{
		databases: make(map[string]infrastructure.Database),
	}

	// Register all databases from config
	for _, dbCFG := range config.Databases() {
		var db infrastructure.Database
		switch dbCFG.Typ {
		case "postgres":
			db = &database.Postgres{
				Config: &database.PostgresConfig{
					Host:     dbCFG.Host,
					Port:     dbCFG.Port,
					User:     dbCFG.User,
					Password: dbCFG.Password,
					Name:     dbCFG.Name,
					SSL:      dbCFG.SSL,
				},
			}
		case "redis":
			db = &database.Redis{
				Config: &database.RedisConfig{
					Host:     dbCFG.Host,
					Port:     dbCFG.Port,
					Password: dbCFG.Password,
				},
			}
		default:
			return nil, fmt.Errorf("unsupported database type: %s", dbCFG.Typ)
		}
		// Connect to the dbPO
		if err := db.Connect(ctx); err != nil {
			return nil, fmt.Errorf("failed to connect database: %s : %w", dbCFG.Typ, err)
		}
		if err := db.RunMigrations(ctx); err != nil {
			return nil, fmt.Errorf("failed to run database migrations: %w", err)
		}
		if err := db.Ping(ctx); err != nil {
			return nil, fmt.Errorf("failed to ping database: %s : %w", dbCFG.Typ, err)
		}
		dbRegistry.databases[dbCFG.Typ] = db
		logger.From(ctx).Info("db registered successfully", "type", dbCFG.Typ)
	}

	logger.From(ctx).Info("all db initialized")

	return dbRegistry, nil
}

// GetPostgres retrieves the Postgres client from the registry.
func (r *DBRegistry) GetPostgres() *sql.DB {
	db, err := r.getDB("postgres")
	if err != nil {
		logger.From(context.Background()).Fatal("get postgres", "err", err)
	}

	return db.(*database.Postgres).DB
}

// GetRedisClient retrieves the Redis client from the registry.
func (r *DBRegistry) GetRedisClient() *redis.Client {
	db, err := r.getDB("redis")
	if err != nil {
		logger.From(context.Background()).Fatal("get redis", "err", err)
	}
	return db.(*database.Redis).Client
}

// CloseAll closes all registered databases.
func (r *DBRegistry) CloseAll(ctx context.Context) error {
	logger.From(ctx).Warn("closing all databases")

	for _, db := range r.databases {
		if err := db.Close(ctx); err != nil {
			return fmt.Errorf("error closing dbPO: %w", err)
		}
	}
	return nil
}

// getDB retrieves a registered dbPO by type.
func (r *DBRegistry) getDB(dbType string) (infrastructure.Database, error) {
	db, exists := r.databases[dbType]
	if !exists {
		return nil, fmt.Errorf("dbPO of type %s not registered", dbType)
	}
	return db, nil
}
