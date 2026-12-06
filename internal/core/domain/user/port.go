package user

import "context"

type DrivenRepository interface {
	// Create stores u and sets its ID; ErrDuplicate when its username is taken.
	Create(ctx context.Context, u *Entity) error
	// ReadByID returns the user with this id, or ErrNotFound.
	ReadByID(ctx context.Context, id int) (*Entity, error)
	// ReadByUsername returns the user with this username, or ErrNotFound.
	ReadByUsername(ctx context.Context, username string) (*Entity, error)
}

// DrivenPasswordHasher makes the hash that is stored in place of a password.
// Making one and checking one take the same, long time.
type DrivenPasswordHasher interface {
	Hash(ctx context.Context, password string) (hash string, err error)
	// Matches reports whether hash was made from password.
	Matches(ctx context.Context, hash, password string) (bool, error)
}

// DrivenTokenIssuer makes the token a user shows, after logging in, to prove who
// they are.
type DrivenTokenIssuer interface {
	Issue(ctx context.Context, userID int) (token string, err error)
	// Verify returns the user token was issued to, or ErrUnauthenticated when
	// Issue did not make it or it has expired.
	Verify(ctx context.Context, token string) (userID int, err error)
}
