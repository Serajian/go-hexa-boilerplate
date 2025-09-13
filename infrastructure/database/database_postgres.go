package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"boilerplate/internal/ports"

	"boilerplate/config"
	"boilerplate/pkg/generate"
	"boilerplate/pkg/logger"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"

	_ "github.com/golang-migrate/migrate/v4/source/file" // justifying it
	_ "github.com/lib/pq"                                // justifying it
)

// PostgresConfig holds configuration settings for a PostgreSQL connection.
type PostgresConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSL      bool
}

// PostgresAdapter is an adapter for interacting with a PostgreSQL database.
// It implements the ports.Database interface for PostgreSQL-specific operations.
type PostgresAdapter struct {
	Config *PostgresConfig
	DB     *sql.DB
}

// Connect establishes a connection to the PostgresSQL dbPO.
func (p *PostgresAdapter) Connect(ctx context.Context) error {
	traceID := config.GetTraceID(ctx)
	var err error

	sslMode := "disable"
	if p.Config.SSL {
		sslMode = "require"
	}

	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		p.Config.Host, p.Config.Port, p.Config.User, p.Config.Password, p.Config.Name, sslMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return generate.Error("failed to open postgres connection", err)
	}

	if err = db.Ping(); err != nil {
		return generate.Error("failed to ping postgres connection", err)
	}

	p.DB = db

	logger.GetLogger().Info(&logger.Log{
		Event:      "postgres connection",
		Error:      nil,
		TraceID:    traceID,
		Additional: nil,
	})

	return err
}

// RunMigrations runs the dbPO migrations.
func (p *PostgresAdapter) RunMigrations(ctx context.Context) error {
	traceID := config.GetTraceID(ctx)

	// initialize driver
	driver, err := postgres.WithInstance(p.DB, &postgres.Config{})
	if err != nil {
		return generate.Error("failed to create migration driver", err)
	}

	// Construct migration path
	currDir, err := os.Getwd()
	if err != nil {
		return generate.Error("failed to get current directory", err)
	}
	migrationsPath := filepath.Join(currDir, "infrastructure/database/migrations")

	// Check if migrations directory exists
	if _, err = os.Stat(migrationsPath); os.IsNotExist(err) {
		return generate.Error("migrations directory does not exist", err)
	}

	// List files in the migrations directory for debugging
	files, err := os.ReadDir(migrationsPath)
	if err != nil {
		return generate.Error("failed to read migrations directory", err)
	}
	for _, file := range files {
		logger.GetLogger().Info(&logger.Log{
			Event:      "run migrations",
			Error:      nil,
			TraceID:    traceID,
			Additional: map[string]interface{}{"migration_file": file.Name()},
		})
	}

	// Initialize migration tool with the dbPO instance
	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file:///%s", migrationsPath),
		p.Config.Name,
		driver,
	)
	if err != nil {
		return generate.Error("failed to create migration instance", err)
	}

	// Run migrations
	if err = m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return generate.Error("failed to run migration", err)
	}

	logger.GetLogger().Info(&logger.Log{
		Event:      "run migrations",
		Error:      nil,
		TraceID:    traceID,
		Additional: nil,
	})
	return nil
}

// Close closes the PostgresSQL dbPO connection.
func (p *PostgresAdapter) Close(ctx context.Context) error {
	traceID := config.GetTraceID(ctx)
	logger.GetLogger().Warn(&logger.Log{
		Event:      "close postgres connection",
		Error:      nil,
		TraceID:    traceID,
		Additional: nil,
	})
	if p.DB != nil {
		return p.DB.Close()
	}
	return nil
}

// Ping tests the PostgresSQL dbPO connection.
func (p *PostgresAdapter) Ping(ctx context.Context) error {
	return p.DB.PingContext(ctx)
}

var _ ports.Database = (*PostgresAdapter)(nil)
