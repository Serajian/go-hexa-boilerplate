//go:build integration

// Package integration holds the tests that need a real Postgres. Run them with
// make test-integration, which starts an empty one and removes it afterwards.
package integration

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"sync/atomic"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

// postgresPort has no default, so the tests never reach a database that
// somebody uses.
var postgresPort = flag.Int("postgres-port", 0, "port of a throwaway Postgres on 127.0.0.1")

func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil { // the app reads migrations/ where it runs
		panic(err)
	}
	m.Run()
}

var databases atomic.Int64

// newDB makes a database for one test, with the tables cmd/migrate makes.
func newDB(t *testing.T) *registry.DBRegistry {
	t.Helper()
	if *postgresPort == 0 {
		t.Fatal("no -postgres-port: run make test-integration")
	}
	pg, err := sql.Open("postgres",
		fmt.Sprintf("postgres://test:test@127.0.0.1:%d/test?sslmode=disable", *postgresPort))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pg.Close() }()
	name := fmt.Sprintf("test_%d", databases.Add(1))
	if _, err = pg.ExecContext(t.Context(), "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}

	db, err := registry.NewDBRegistry(t.Context(), []config.DatabaseConfig{{
		Typ:      "postgres",
		Host:     "127.0.0.1",
		Port:     *postgresPort,
		User:     "test",
		Password: "test",
		Name:     name,
	}}, logger.Nop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := db.CloseAll(context.Background()); closeErr != nil {
			t.Error(closeErr)
		}
	})
	if err = db.Migrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	return db
}
