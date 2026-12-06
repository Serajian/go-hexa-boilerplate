package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/user"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/database/sqlscan"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

type UserRepository struct {
	pg *sql.DB
}

func NewUserRepository(db *registry.DBRegistry) (*UserRepository, error) {
	pg, err := db.Postgres()
	if err != nil {
		return nil, err
	}
	return &UserRepository{pg: pg}, nil
}

func (r *UserRepository) Create(ctx context.Context, u *user.Entity) error {
	const query string = `
INSERT INTO users (username,password_hash,user_role)
VALUES ($1,$2,$3)
RETURNING id`
	err := r.pg.QueryRowContext(ctx, query, u.Username, u.PasswordHash, u.Role).Scan(&u.ID)
	switch {
	case sqlscan.IsUniqueViolation(err):
		return user.ErrDuplicate
	case err != nil:
		return user.ErrInternal.Wrap(err)
	}
	return nil
}

// userColumns are the columns scanUser reads, in its order.
const userColumns = `id,username,password_hash,user_role,i_at,u_at,d_at`

func (r *UserRepository) ReadByUsername(
	ctx context.Context,
	username string,
) (*user.Entity, error) {
	const query string = `SELECT ` + userColumns + ` FROM users WHERE username = $1 AND d_at IS NULL`

	u, err := sqlscan.One(ctx, r.pg, query, scanUser, username)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, user.ErrNotFound
	case err != nil:
		return nil, user.ErrInternal.Wrap(err)
	}
	return u, nil
}

var _ user.DrivenRepository = (*UserRepository)(nil)

// scanUser reads one users row, in userColumns order.
func scanUser(row sqlscan.Row) (*user.Entity, error) {
	var u user.Entity
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.IAT, &u.UAT, &u.DAT)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
