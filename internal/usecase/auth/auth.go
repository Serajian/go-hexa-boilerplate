// Package auth holds the use cases that let users in.
package auth

import "context"

// userService is what these use cases need from the user domain.
type userService interface {
	Login(ctx context.Context, username, password string) (token string, err error)
	AuthorizeAdmin(ctx context.Context, token string) error
	EnsureAdmin(ctx context.Context, username, password string) error
}

type UseCase struct {
	users userService
}

func New(users userService) *UseCase {
	return &UseCase{users: users}
}
