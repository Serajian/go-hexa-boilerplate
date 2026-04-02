package config

import (
	"strings"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog/log"
)

type JWTConfig struct {
	Signature     []byte
	AccessKey     string
	RefreshKey    string
	Issuer        string
	parser        *jwt.Parser
	leeway        int
	validDuration int
}

func (cfg *JWTConfig) Validate() error {
	if len(cfg.Signature) == 0 {
		return errs.InternalErr("jwt signature is empty")
	}
	if cfg.leeway < 0 {
		return errs.InternalErr("jwt leeway is invalid")
	}
	if cfg.validDuration <= 0 {
		return errs.InternalErr("jwt valid duration is invalid")
	}
	return nil
}

func (cfg *JWTConfig) SigningMethod() jwt.SigningMethod { return jwt.SigningMethodHS256 }

func (cfg *JWTConfig) Leeway() time.Duration { return time.Duration(cfg.leeway) * time.Minute }

func (cfg *JWTConfig) ValidDuration() time.Duration {
	return time.Duration(cfg.validDuration) * time.Hour
}

func (cfg *JWTConfig) ParserWithClaims(tokenStr string, claims jwt.Claims) (*jwt.Token, error) {
	return cfg.parser.ParseWithClaims(
		tokenStr,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method.Alg() != cfg.SigningMethod().Alg() {
				return nil, errs.UnauthorizedErr("invalid signing method")
			}
			return cfg.Signature, nil
		},
	)
}

func initJWTConfig(issuer string) *JWTConfig {
	sig := strings.TrimSpace(getEnv(envJWTSignature, ""))
	leeway := getEnvAsInt(envJWTLeeway, 1)
	validDuration := getEnvAsInt(envJWTValidDuration, 1)

	cfg := &JWTConfig{
		Signature:     []byte(sig),
		AccessKey:     "access_token",
		RefreshKey:    "refresh_token",
		Issuer:        issuer,
		leeway:        leeway,
		validDuration: validDuration,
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
