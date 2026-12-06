package token_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/token"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/user"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/jwt"
)

// signer returns a Signer whose secret is the letter key over and over, and
// whose tokens are good for valid.
func signer(t *testing.T, key string, valid time.Duration) *jwt.Signer {
	t.Helper()
	s, err := jwt.New(config.JWTConfig{
		Signature:     []byte(strings.Repeat(key, 32)),
		Issuer:        "app",
		ValidDuration: valid,
	})
	if err != nil {
		t.Fatalf("jwt.New = %v, want no error", err)
	}
	return s
}

func TestVerifyTellsWhichUserATokenWasIssuedTo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tokens := token.NewUserTokenIssuer(signer(t, "s", time.Hour))

	for _, id := range []int{1, 42} {
		issued, err := tokens.Issue(ctx, id)
		if err != nil {
			t.Fatalf("Issue(%d) = %v, want no error", id, err)
		}
		if got, err := tokens.Verify(ctx, issued); err != nil || got != id {
			t.Errorf("Verify = %d, %v; want %d", got, err, id)
		}
	}
}

func TestVerifyRefusesATokenItDidNotIssueOrThatHasExpired(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	sign := func(s *jwt.Signer, subject string) string {
		signed, err := s.Sign(jwt.Claims{Subject: subject})
		if err != nil {
			t.Fatalf("Sign = %v, want no error", err)
		}
		return signed
	}
	ours := signer(t, "s", time.Hour)
	tests := map[string]string{
		"no token":           "",
		"not a token":        "let me in",
		"another's":          sign(signer(t, "x", time.Hour), "42"),
		"expired":            sign(signer(t, "s", time.Nanosecond), "42"),
		"cut short":          sign(ours, "42")[:40],
		"for nobody we know": sign(ours, "ali"),
	}
	for name, given := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := token.NewUserTokenIssuer(ours).Verify(ctx, given)
			if !errors.Is(err, user.ErrUnauthenticated) || got != 0 {
				t.Errorf("Verify = %d, %v; want no user, %v", got, err, user.ErrUnauthenticated)
			}
		})
	}
}
