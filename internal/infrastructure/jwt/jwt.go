// Package jwt signs and verifies access tokens. A driven adapter uses it to
// implement a domain's token port; the Bearer header is the HTTP layer's
// business, so this package only ever sees the token itself.
package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/config"
	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	// ErrInvalidToken reports a token that is malformed, not signed by this
	// Signer, from another issuer or carrying no subject.
	ErrInvalidToken = errors.New("jwt: invalid token")
	// ErrExpired reports a well-formed token past its expiry.
	ErrExpired = errors.New("jwt: token expired")
)

// Claims is what a token says. Subject is the id of the user it was issued to;
// add a field here, and to claims below, for each new thing a token must carry.
type Claims struct {
	Subject string
}

// claims is the wire form of Claims.
type claims struct {
	gojwt.RegisteredClaims
}

// Signer signs and verifies tokens with one secret. It is safe for concurrent use.
type Signer struct {
	secret []byte
	issuer string
	ttl    time.Duration
	now    func() time.Time
	parser *gojwt.Parser
}

// New returns a Signer configured from the environment; it fails on a config
// that would make tokens unsafe, so the app does not start with one.
func New() (*Signer, error) {
	return newSigner(*config.JWT(), time.Now)
}

func newSigner(cfg config.JWTConfig, now func() time.Time) (*Signer, error) {
	switch {
	case len(cfg.Signature) < minSecretLen:
		return nil, fmt.Errorf(
			"jwt: secret must be at least %d bytes, got %d",
			minSecretLen,
			len(cfg.Signature),
		)
	case cfg.Issuer == "":
		return nil, errors.New("jwt: issuer is empty")
	case cfg.ValidDuration <= 0:
		return nil, errors.New("jwt: valid duration must be positive")
	case cfg.Leeway < 0:
		return nil, errors.New("jwt: leeway must not be negative")
	}
	return &Signer{
		secret: cfg.Signature,
		issuer: cfg.Issuer,
		ttl:    cfg.ValidDuration,
		now:    now,
		parser: gojwt.NewParser(
			gojwt.WithValidMethods([]string{signingMethod.Alg()}),
			gojwt.WithIssuer(cfg.Issuer),
			gojwt.WithLeeway(cfg.Leeway),
			gojwt.WithExpirationRequired(),
			gojwt.WithIssuedAt(),
			gojwt.WithTimeFunc(now),
		),
	}, nil
}

// Sign returns a token for c, valid from now for the configured duration.
func (s *Signer) Sign(c Claims) (string, error) {
	if c.Subject == "" {
		return "", errors.New("jwt: sign: subject is empty")
	}
	now := s.now()
	token := gojwt.NewWithClaims(signingMethod, claims{RegisteredClaims: gojwt.RegisteredClaims{
		Issuer:    s.issuer,
		Subject:   c.Subject,
		ExpiresAt: gojwt.NewNumericDate(now.Add(s.ttl)),
		NotBefore: gojwt.NewNumericDate(now),
		IssuedAt:  gojwt.NewNumericDate(now),
		ID:        uuid.NewString(),
	}})
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("jwt: sign: %w", err)
	}
	return signed, nil
}

// Verify checks token — algorithm, signature, issuer, expiry — and returns its
// claims. It fails with ErrExpired or ErrInvalidToken.
func (s *Signer) Verify(token string) (Claims, error) {
	var c claims
	_, err := s.parser.ParseWithClaims(
		token,
		&c,
		func(*gojwt.Token) (any, error) { return s.secret, nil },
	)
	switch {
	case errors.Is(err, gojwt.ErrTokenExpired):
		return Claims{}, fmt.Errorf("%w: %w", ErrExpired, err)
	case err != nil:
		return Claims{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	case c.Subject == "":
		return Claims{}, fmt.Errorf("%w: no subject", ErrInvalidToken)
	}
	return Claims{Subject: c.Subject}, nil
}
