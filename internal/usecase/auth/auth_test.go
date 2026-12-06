package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/user"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/auth"
)

// spyUsers records who the use case asks the user service about.
type spyUsers struct {
	login, admin [2]string // username, password
	token        string
	err          error
}

func (s *spyUsers) Login(_ context.Context, username, password string) (string, error) {
	s.login = [2]string{username, password}
	if s.err != nil {
		return "", s.err
	}
	return "a token", nil
}

func (s *spyUsers) EnsureAdmin(_ context.Context, username, password string) error {
	s.admin = [2]string{username, password}
	return s.err
}

func (s *spyUsers) AuthorizeAdmin(_ context.Context, token string) error {
	s.token = token
	return s.err
}

func TestLoginReturnsTheTokenOfTheUser(t *testing.T) {
	t.Parallel()
	spy := &spyUsers{}

	got, err := auth.New(spy).
		Login(context.Background(), auth.LoginInput{Username: "ali", Password: "secret"})

	if err != nil || got != "a token" {
		t.Errorf("Login = %q, %v; want a token", got, err)
	}
	if want := [2]string{"ali", "secret"}; spy.login != want {
		t.Errorf("asked to log in %q, want %q", spy.login, want)
	}
}

func TestLoginPassesTheReasonOfARefusalOn(t *testing.T) {
	t.Parallel()
	spy := &spyUsers{err: user.ErrWrongCredentials}

	got, err := auth.New(spy).Login(context.Background(), auth.LoginInput{})

	if !errors.Is(err, user.ErrWrongCredentials) || got != "" {
		t.Errorf("Login = %q, %v; want no token, %v", got, err, user.ErrWrongCredentials)
	}
}

func TestEnsureAdminAsksForTheGivenAdmin(t *testing.T) {
	t.Parallel()
	spy := &spyUsers{err: user.ErrInvalidPassword}

	err := auth.New(spy).
		EnsureAdmin(context.Background(), auth.EnsureAdminInput{Username: "root", Password: "x"})

	if !errors.Is(err, user.ErrInvalidPassword) {
		t.Errorf("EnsureAdmin = %v, want %v", err, user.ErrInvalidPassword)
	}
	if want := [2]string{"root", "x"}; spy.admin != want {
		t.Errorf("asked for the admin %q, want %q", spy.admin, want)
	}
}

func TestAuthorizeAdminAsksAboutTheGivenToken(t *testing.T) {
	t.Parallel()
	for _, want := range []error{nil, user.ErrNotAdmin} {
		spy := &spyUsers{err: want}

		err := auth.New(spy).AuthorizeAdmin(context.Background(), "a token")

		if !errors.Is(err, want) || spy.token != "a token" {
			t.Errorf("AuthorizeAdmin = %v, asked about %q; want %v, a token", err, spy.token, want)
		}
	}
}
