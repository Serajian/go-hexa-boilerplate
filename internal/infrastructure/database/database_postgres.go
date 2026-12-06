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
	"github.com/golang-migrate/migrate/v4/source"
	_ "github.com/golang-migrate/migrate/v4/source/file" // registers the file:// migration source
	"github.com/lib/pq"                                  // also registers the postgres driver
)

// undefinedTable is the code PostgreSQL refuses a query with when its table does not exist.
const undefinedTable = "42P01"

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

// CheckMigrated fails while the database misses a migration of the migrations
// directory. One it has beyond them is fine: during a deploy the old copies of
// the app keep running on a database the new one has already migrated.
func (p *Postgres) CheckMigrated(ctx context.Context) error {
	files, err := os.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}
	var newest uint
	for _, file := range files {
		if m, parseErr := source.Parse(file.Name()); parseErr == nil {
			newest = max(newest, m.Version)
		}
	}

	var version uint
	var dirty bool
	err = p.DB.QueryRowContext(ctx, `SELECT version, dirty FROM schema_migrations`).
		Scan(&version, &dirty)
	var pqErr *pq.Error
	switch {
	case errors.Is(err, sql.ErrNoRows), errors.As(err, &pqErr) && pqErr.Code == undefinedTable:
		return errors.New("the database has no tables yet: run migrate first")
	case err != nil:
		return fmt.Errorf("failed to read the migration version: %w", err)
	case dirty:
		return fmt.Errorf(
			"migration %d of the database failed half-way: repair it by hand",
			version,
		)
	case version < newest:
		return fmt.Errorf(
			"the database is at migration %d and the app needs %d: run migrate first",
			version,
			newest,
		)
	}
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
