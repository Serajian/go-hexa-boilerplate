package registry

import (
	"context"
	"database/sql"
	"fmt"

	"boilerplate/config"
	"boilerplate/infrastructure/db"
	"boilerplate/internal/ports"
	"boilerplate/pkg/logger"

	"github.com/go-redis/redis/v8"
)

// DBRegistry manages a collection of database adapters and their connections.
// It maintains a map of database instances and a trace ID for logging purposes.
type DBRegistry struct {
	databases map[string]ports.Database
	traceID   string
}

// NewDBRegistry creates a new DB and registers all dbPO adapters.
func NewDBRegistry(ctx context.Context) (*DBRegistry, error) {
	traceID := config.GetTraceID(ctx)

	dbRegistry := &DBRegistry{
		databases: make(map[string]ports.Database),
		traceID:   traceID,
	}

	// Register all databases from config
	for _, dbCFG := range config.Get().DBConfig {
		var database ports.Database
		switch dbCFG.Type {
		case "postgres":
			database = &db.PostgresAdapter{
				Config: &db.PostgresConfig{
					Host:     dbCFG.Host,
					Port:     dbCFG.Port,
					User:     dbCFG.User,
					Password: dbCFG.Password,
					Name:     dbCFG.Name,
					SSL:      dbCFG.SSL,
				},
			}
		case "redis":
			database = &db.RedisAdapter{
				Config: &db.RedisConfig{
					Host:     dbCFG.Host,
					Port:     dbCFG.Port,
					Password: dbCFG.Password,
				},
			}
		default:
			return nil, fmt.Errorf("unsupported database type: %s", dbCFG.Type)
		}
		// Connect to the dbPO
		if err := database.Connect(ctx); err != nil {
			return nil, fmt.Errorf("failed to connect database: %s : %w", dbCFG.Type, err)
		}
		if err := database.RunMigrations(ctx); err != nil {
			return nil, fmt.Errorf("failed to run database migrations: %w", err)
		}
		if err := database.Ping(ctx); err != nil {
			return nil, fmt.Errorf("failed to ping database: %s : %w", dbCFG.Type, err)
		}
		dbRegistry.databases[dbCFG.Type] = database
	}
	return dbRegistry, nil
}

// GetPostgres retrieves the Postgres client from the registry.
func (r *DBRegistry) GetPostgres() *sql.DB {
	database, err := r.getDB("postgres")
	if err != nil {
		logger.GetLogger().Fatal(&logger.Log{
			Event:      "connect to postgre",
			Error:      err,
			TraceID:    r.traceID,
			Additional: nil,
		})
	}
	return database.(*db.PostgresAdapter).DB
}

// GetRedisClient retrieves the Redis client from the registry.
func (r *DBRegistry) GetRedisClient() *redis.Client {
	database, err := r.getDB("redis")
	if err != nil {
		logger.GetLogger().Fatal(&logger.Log{
			Event:      "connect to redis",
			Error:      err,
			TraceID:    r.traceID,
			Additional: nil,
		})
	}
	return database.(*db.RedisAdapter).Client
}

// CloseAll closes all registered databases.
func (r *DBRegistry) CloseAll(ctx context.Context) error {
	for _, database := range r.databases {
		if err := database.Close(ctx); err != nil {
			return fmt.Errorf("error closing dbPO: %w", err)
		}
	}
	return nil
}

// getDB retrieves a registered dbPO by type.
func (r *DBRegistry) getDB(dbType string) (ports.Database, error) {
	database, exists := r.databases[dbType]
	if !exists {
		return nil, fmt.Errorf("dbPO of type %s not registered", dbType)
	}
	return database, nil
}
