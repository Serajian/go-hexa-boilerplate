package auth

import "context"

// AuthorizeAdmin returns nil when token is an admin's, or an errs error saying
// why whoever shows it may not pass.
func (u *UseCase) AuthorizeAdmin(ctx context.Context, token string) error {
	return u.users.AuthorizeAdmin(ctx, token)
}
