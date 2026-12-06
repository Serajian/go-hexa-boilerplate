package bootstrap

import (
	"context"
	"errors"
	"slices"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

// Migrate runs the program that brings the database tables up to date and
// ends. It returns the exit code.
func Migrate() int {
	return start("migrate", runMigrate)
}

func runMigrate(ctx context.Context, cfg *config.Config, log *logger.Logger) error {
	// it needs nothing but Postgres, so nothing else has to be up
	dbs := slices.DeleteFunc(slices.Clone(cfg.Databases), func(c config.DatabaseConfig) bool {
		return c.Typ != "postgres"
	})
	db, err := registry.NewDBRegistry(ctx, dbs, log)
	if err != nil {
		return err
	}
	return errors.Join(db.Migrate(ctx), db.CloseAll(ctx))
}
