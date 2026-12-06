package auth

import "context"

type LoginInput struct {
	Username string
	Password string
}

// Login returns the token a user shows with every request from then on.
func (u *UseCase) Login(ctx context.Context, in LoginInput) (token string, err error) {
	return u.users.Login(ctx, in.Username, in.Password)
}
