// Package token implements the domains' token ports on top of
// internal/infrastructure/jwt.
package token

import (
	"context"
	"strconv"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/user"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/jwt"
)

type UserTokenIssuer struct {
	signer *jwt.Signer
}

func NewUserTokenIssuer(signer *jwt.Signer) *UserTokenIssuer {
	return &UserTokenIssuer{signer: signer}
}

// Issue returns a token that names the user by id and nothing else: what the
// user may do is asked of the database, where it can change.
func (t *UserTokenIssuer) Issue(_ context.Context, userID int) (string, error) {
	issued, err := t.signer.Sign(jwt.Claims{Subject: strconv.Itoa(userID)})
	if err != nil {
		return "", user.ErrInternal.Wrap(err)
	}
	return issued, nil
}

func (t *UserTokenIssuer) Verify(_ context.Context, issued string) (int, error) {
	claims, err := t.signer.Verify(issued)
	if err != nil {
		return 0, user.ErrUnauthenticated.Wrap(err)
	}
	id, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return 0, user.ErrUnauthenticated.Wrap(err)
	}
	return id, nil
}

var _ user.DrivenTokenIssuer = (*UserTokenIssuer)(nil)
