package token_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/token"
	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/jwt"
)

func TestIssueGivesATokenThatNamesItsUser(t *testing.T) {
	t.Parallel()
	signer, err := jwt.New(config.JWTConfig{
		Signature:     []byte(strings.Repeat("s", 32)),
		Issuer:        "app",
		ValidDuration: time.Hour,
	})
	if err != nil {
		t.Fatalf("jwt.New = %v, want no error", err)
	}

	issued, err := token.NewUserTokenIssuer(signer).Issue(context.Background(), 42)
	if err != nil {
		t.Fatalf("Issue = %v, want no error", err)
	}

	if claims, err := signer.Verify(issued); err != nil || claims.Subject != "42" {
		t.Errorf("token says %+v, %v; want subject 42", claims, err)
	}
}
