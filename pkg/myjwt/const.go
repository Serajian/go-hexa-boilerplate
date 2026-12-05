package myjwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AccessKey  = "access_token"  // subject of an access token
	RefreshKey = "refresh_token" // subject of a refresh token
)

var signingMethod = jwt.SigningMethodHS256

// Config holds the per-deployment settings. Its fields match
// internal/config.JWTConfig, so a caller converts with myjwt.Config(*cfg).
type Config struct {
	Signature     []byte
	Issuer        string
	Leeway        time.Duration
	ValidDuration time.Duration
}

func (c Config) parser() *jwt.Parser {
	return jwt.NewParser(
		jwt.WithValidMethods([]string{signingMethod.Alg()}),
		jwt.WithLeeway(c.Leeway),
		jwt.WithIssuedAt(),
		jwt.WithExpirationRequired(),
	)
}

func (c Config) keyFunc(token *jwt.Token) (any, error) {
	if token.Method.Alg() != signingMethod.Alg() {
		return nil, ErrInvalidToken
	}
	return c.Signature, nil
}
