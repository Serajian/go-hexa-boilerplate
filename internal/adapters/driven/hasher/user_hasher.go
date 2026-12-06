// Package hasher implements the domains' password ports on top of
// internal/infrastructure/password.
package hasher

import (
	"context"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/user"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/password"
)

type UserHasher struct{}

func (UserHasher) Hash(_ context.Context, plain string) (string, error) {
	hash, err := password.Hash(plain)
	if err != nil {
		return "", user.ErrInternal.Wrap(err)
	}
	return hash, nil
}

func (UserHasher) Matches(_ context.Context, hash, plain string) (bool, error) {
	ok, err := password.Matches(hash, plain)
	if err != nil {
		return false, user.ErrInternal.Wrap(err)
	}
	return ok, nil
}

var _ user.DrivenPasswordHasher = UserHasher{}
