package user

import (
	"context"
	"errors"
)

type Service struct {
	repo      DrivenRepository
	passwords DrivenPasswordHasher
	tokens    DrivenTokenIssuer
}

func NewService(
	repo DrivenRepository, passwords DrivenPasswordHasher, tokens DrivenTokenIssuer,
) *Service {
	return &Service{repo: repo, passwords: passwords, tokens: tokens}
}

// Login returns a token for the user with this username and password, or
// ErrWrongCredentials.
func (s *Service) Login(ctx context.Context, username, password string) (string, error) {
	u, err := s.repo.ReadByUsername(ctx, username)
	if errors.Is(err, ErrNotFound) {
		// Takes as long as checking a password: an answer that comes sooner
		// would tell which usernames exist.
		_, _ = s.passwords.Hash(ctx, password)
		return "", ErrWrongCredentials
	}
	if err != nil {
		return "", err
	}

	ok, err := s.passwords.Matches(ctx, u.PasswordHash, password)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrWrongCredentials
	}
	return s.tokens.Issue(ctx, u.ID)
}

// AuthorizeAdmin lets in the admin token was issued to, and nobody else: for
// them it is ErrUnauthenticated or ErrNotAdmin. It asks the repository every
// time, so whoever is deleted or loses the role is kept out at once.
func (s *Service) AuthorizeAdmin(ctx context.Context, token string) error {
	id, err := s.tokens.Verify(ctx, token)
	if err != nil {
		return err
	}
	u, err := s.repo.ReadByID(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return ErrUnauthenticated // deleted since they logged in
	}
	if err != nil {
		return err
	}
	if u.Role != AdminRole {
		return ErrNotAdmin
	}
	return nil
}

// EnsureAdmin creates an admin with this username and password, unless the
// username is taken: then it changes nothing, the password included.
func (s *Service) EnsureAdmin(ctx context.Context, username, password string) error {
	_, err := s.repo.ReadByUsername(ctx, username)
	if !errors.Is(err, ErrNotFound) {
		return err // nil when the user is there
	}

	admin := &Entity{Username: username, Role: AdminRole}
	if err = admin.validate(); err != nil {
		return err
	}
	if err = validatePassword(password); err != nil {
		return err
	}
	if admin.PasswordHash, err = s.passwords.Hash(ctx, password); err != nil {
		return err
	}
	err = s.repo.Create(ctx, admin)
	if errors.Is(err, ErrDuplicate) {
		return nil // another instance, starting too, was first
	}
	return err
}
