package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file" // registers the file:// migration source
	_ "github.com/lib/pq"                                // registers the postgres driver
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

// Postgres owns the connection pool to one PostgreSQL database and its migrations.
type Postgres struct {
	Log    *logger.Logger
	Config *PostgresConfig
	DB     *sql.DB
}

// Connect establishes a connection to the PostgreSQL database.
func (p *Postgres) Connect(ctx context.Context) error {
	sslMode := "disable"
	if p.Config.SSL {
		sslMode = "require"
	}

	// A URL, because the driver's "password=x dbname=y" form misreads a value that
	// is empty or holds a space, a quote or a backslash.
	connStr := "postgres://?" + url.Values{
		"host":     {p.Config.Host},
		"port":     {strconv.Itoa(p.Config.Port)},
		"user":     {p.Config.User},
		"password": {p.Config.Password},
		"dbname":   {p.Config.Name},
		"sslmode":  {sslMode},
	}.Encode()

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to open postgres connection: %w", err)
	}

	if err = db.Ping(); err != nil {
		return fmt.Errorf("failed to ping postgres connection: %w", err)
	}

	p.DB = db

	p.Log.Info(ctx, "connected postgres")

	return err
}

// RunMigrations runs the database migrations.
func (p *Postgres) RunMigrations(ctx context.Context) error {
	p.Log.Info(ctx, "start postgres migrations up")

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
		p.Log.Info(ctx, "run migrations", "migration_file", file.Name())
	}

	// Initialize migration tool with the database instance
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

	p.Log.Info(ctx, "finish sql migrations")

	return nil
}

// Close closes the PostgreSQL database connection.
func (p *Postgres) Close(ctx context.Context) error {
	p.Log.Warn(ctx, "closing postgres connection")

	if p.DB != nil {
		return p.DB.Close()
	}
	return nil
}

// Ping tests the PostgreSQL database connection.
func (p *Postgres) Ping(ctx context.Context) error {
	p.Log.Info(ctx, "pinging postgres")

	return p.DB.PingContext(ctx)
}
