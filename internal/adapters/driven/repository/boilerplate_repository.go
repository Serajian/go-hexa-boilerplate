package repository

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/boilerplate"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

// BoilerplateRepository reports whether one store of the app answers. It
// changes nothing in the store: it only pings it.
type BoilerplateRepository struct {
	name string
	ping func(ctx context.Context) error
}

// NewBoilerplateRepositories returns one checker per store the app needs
// (Postgres, Redis), so the health report names the one that fails.
func NewBoilerplateRepositories(
	db *registry.DBRegistry,
) ([]boilerplate.DrivenHealthChecker, error) {
	pg, err := db.Postgres()
	if err != nil {
		return nil, err
	}
	rdb, err := db.Redis()
	if err != nil {
		return nil, err
	}
	return []boilerplate.DrivenHealthChecker{
		&BoilerplateRepository{name: "POSTGRES", ping: pg.PingContext},
		&BoilerplateRepository{name: "REDIS", ping: func(ctx context.Context) error {
			return rdb.Ping(ctx).Err()
		}},
	}, nil
}

func (r *BoilerplateRepository) Name() string { return r.name }

func (r *BoilerplateRepository) Check(ctx context.Context) error { return r.ping(ctx) }

var _ boilerplate.DrivenHealthChecker = (*BoilerplateRepository)(nil)
