package jwt

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"

	gojwt "github.com/golang-jwt/jwt/v5"
)

var (
	t0     = time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	secret = []byte(strings.Repeat("s", minSecretLen))
	cfg    = config.JWTConfig{
		Signature:     secret,
		Issuer:        "app",
		Leeway:        time.Minute,
		ValidDuration: time.Hour,
	}
)

// signerAt returns a Signer whose clock reads now.
func signerAt(t *testing.T, c config.JWTConfig, now time.Time) *Signer {
	t.Helper()
	s, err := newSigner(c, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestVerifyReturnsTheSubjectOfASignedToken(t *testing.T) {
	t.Parallel()
	token, err := signerAt(t, cfg, t0).Sign(Claims{Subject: "user-42"})
	if err != nil {
		t.Fatal(err)
	}

	got, err := signerAt(t, cfg, t0.Add(30*time.Minute)).Verify(token)
	if err != nil || got.Subject != "user-42" {
		t.Errorf("Verify = %+v, %v; want subject user-42, nil", got, err)
	}
}

func TestVerifyRejectsAnExpiredToken(t *testing.T) {
	t.Parallel()
	token, _ := signerAt(t, cfg, t0).Sign(Claims{Subject: "user-42"})

	_, err := signerAt(t, cfg, t0.Add(cfg.ValidDuration+cfg.Leeway+time.Second)).Verify(token)
	if !errors.Is(err, ErrExpired) {
		t.Errorf("Verify error = %v; want ErrExpired", err)
	}
}

func TestVerifyRejectsTokensItDidNotIssue(t *testing.T) {
	t.Parallel()
	other := cfg
	other.Signature = []byte(strings.Repeat("x", minSecretLen))
	otherIssuer := cfg
	otherIssuer.Issuer = "someone-else"
	unsigned, _ := gojwt.NewWithClaims(gojwt.SigningMethodNone, gojwt.RegisteredClaims{
		Issuer: cfg.Issuer, Subject: "user-42", ExpiresAt: gojwt.NewNumericDate(t0.Add(time.Hour)),
	}).SignedString(gojwt.UnsafeAllowNoneSignatureType)

	cases := map[string]string{
		"another secret": mustSign(t, other),
		"another issuer": mustSign(t, otherIssuer),
		"alg none":       unsigned,
		"not a token":    "abc.def.ghi",
	}
	for name, token := range cases {
		if _, err := signerAt(t, cfg, t0).Verify(token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: Verify error = %v; want ErrInvalidToken", name, err)
		}
	}
}

func mustSign(t *testing.T, c config.JWTConfig) string {
	t.Helper()
	token, err := signerAt(t, c, t0).Sign(Claims{Subject: "user-42"})
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestSignRejectsAnEmptySubject(t *testing.T) {
	t.Parallel()

	if _, err := signerAt(t, cfg, t0).Sign(Claims{}); err == nil {
		t.Error("want an error for a token with no subject, got nil")
	}
}

func TestNewSignerRejectsAnUnsafeConfig(t *testing.T) {
	t.Parallel()
	cases := map[string]func(c *config.JWTConfig){
		"short secret":    func(c *config.JWTConfig) { c.Signature = []byte("short") },
		"no issuer":       func(c *config.JWTConfig) { c.Issuer = "" },
		"no valid time":   func(c *config.JWTConfig) { c.ValidDuration = 0 },
		"negative leeway": func(c *config.JWTConfig) { c.Leeway = -time.Second },
	}
	for name, change := range cases {
		c := cfg
		change(&c)
		if _, err := newSigner(c, time.Now); err == nil {
			t.Errorf("%s: want an error, got nil", name)
		}
	}
}
