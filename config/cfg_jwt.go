package config

import (
	"strings"
	"time"

	"boilerplate/pkg/apperror"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog/log"
)

type JWTConfig struct {
	parser        *jwt.Parser
	signature     []byte
	leeway        int
	validDuration int
	accessKey     string
	refreshKey    string
	issuer        string
}

func (cfg *JWTConfig) Validate() error {
	if len(cfg.signature) == 0 {
		return apperror.NewErrInternal("jwt signature is empty")
	}
	if cfg.leeway < 0 {
		return apperror.NewErrInternal("jwt leeway is invalid")
	}
	if cfg.validDuration <= 0 {
		return apperror.NewErrInternal("jwt valid duration is invalid")
	}
	return nil
}

func (cfg *JWTConfig) SigningMethod() jwt.SigningMethod { return jwt.SigningMethodHS256 }

func (cfg *JWTConfig) Signature() []byte { return cfg.signature }

func (cfg *JWTConfig) Leeway() time.Duration { return time.Duration(cfg.leeway) * time.Minute }

func (cfg *JWTConfig) ValidDuration() time.Duration {
	return time.Duration(cfg.validDuration) * time.Hour
}

func (cfg *JWTConfig) AccessToken() string { return cfg.accessKey }

func (cfg *JWTConfig) RefreshToken() string { return cfg.refreshKey }

func (cfg *JWTConfig) Issuer() string { return cfg.issuer }

func (cfg *JWTConfig) ParserWithClaims(tokenStr string, claims jwt.Claims) (*jwt.Token, error) {
	return cfg.parser.ParseWithClaims(
		tokenStr,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method.Alg() != cfg.SigningMethod().Alg() {
				return nil, apperror.NewErrUnauthorized("invalid signing method")
			}
			return cfg.Signature(), nil
		},
	)
}

func initJWTConfig(issuer string) *JWTConfig {
	sig := strings.TrimSpace(getEnv(envJWTSignature, ""))
	leeway := getEnvAsInt(envJWTLeeway, 1)
	validDuration := getEnvAsInt(envJWTValidDuration, 1)

	cfg := &JWTConfig{
		signature:     []byte(sig),
		leeway:        leeway,
		validDuration: validDuration,
		accessKey:     "access_token",
		refreshKey:    "refresh_token",
		issuer:        issuer,
	}

	cfg.parser = jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithLeeway(cfg.Leeway()),
		jwt.WithIssuedAt(),
		jwt.WithExpirationRequired(),
	)

	if err := cfg.Validate(); err != nil {
		log.Panic().Err(err).Msg("jwt validation failed")
	}
	return cfg
}
