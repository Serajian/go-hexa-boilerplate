package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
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

// Postgres is an adapter for interacting with a PostgreSQL database.
// It implements the ports.Database interface for PostgreSQL-specific operations.
type Postgres struct {
	Config *PostgresConfig
	DB     *sql.DB
}

// Connect establishes a connection to the PostgresSQL dbPO.
func (p *Postgres) Connect(ctx context.Context) error {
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
		return fmt.Errorf("failed to open postgres connection: %w", err)
	}

	if err = db.Ping(); err != nil {
		return fmt.Errorf("failed to ping postgres connection: %w", err)
	}

	p.DB = db

	logger.From(ctx).Info("connected postgres")

	return err
}

// RunMigrations runs the dbPO migrations.
func (p *Postgres) RunMigrations(ctx context.Context) error {
	logger.From(ctx).Info("start postgres migrations up")

	// initialize driver
	driver, err := postgres.WithInstance(p.DB, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create migration driver: %w", err)
	}

	// Construct migration path
	currDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}
	migrationsPath := filepath.Join(currDir, "migrations")

	// Check if migrations directory exists
	if _, err = os.Stat(migrationsPath); os.IsNotExist(err) {
		return fmt.Errorf("migrations directory does not exist: %w", err)
	}

	// List files in the migrations directory for debugging
	files, err := os.ReadDir(migrationsPath)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}
	for _, file := range files {
		logger.From(ctx).Info("run migrations", "migration_file", file.Name())
	}

	// Initialize migration tool with the dbPO instance
	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file:///%s", migrationsPath),
		p.Config.Name,
		driver,
	)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}

	// Run migrations
	if err = m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to run migration: %w", err)
	}

	logger.From(ctx).Info("finish sql migrations")

	return nil
}

// Close closes the PostgresSQL dbPO connection.
func (p *Postgres) Close(ctx context.Context) error {
	logger.From(ctx).Warn("closing postgres connection")

	if p.DB != nil {
		return p.DB.Close()
	}
	return nil
}

// Ping tests the PostgresSQL dbPO connection.
func (p *Postgres) Ping(ctx context.Context) error {
	logger.From(ctx).Info("pinging postgres")

	return p.DB.PingContext(ctx)
}

var _ infrastructure.Database = (*Postgres)(nil)
