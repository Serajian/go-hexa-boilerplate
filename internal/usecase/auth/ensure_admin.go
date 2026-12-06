package auth

import "context"

type EnsureAdminInput struct {
	Username string
	Password string
}

// EnsureAdmin creates the first admin, unless there is already a user with that
// username; the app calls it when it starts.
func (u *UseCase) EnsureAdmin(ctx context.Context, in EnsureAdminInput) error {
	return u.users.EnsureAdmin(ctx, in.Username, in.Password)
}
