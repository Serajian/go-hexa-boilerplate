package config

import (
	"strings"
	"time"

	"boilerplate/pkg/apperror"

	"github.com/golang-jwt/jwt/v5"
)

type JWTConfig struct {
	parser        *jwt.Parser
	signature     []byte
	leeway        int
	validDuration int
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

func (cfg *JWTConfig) Signature() []byte { return cfg.signature }

func (cfg *JWTConfig) Leeway() time.Duration { return time.Duration(cfg.leeway) * time.Minute }

func (cfg *JWTConfig) ValidDuration() time.Duration {
	return time.Duration(cfg.validDuration) * time.Hour
}

func (cfg *JWTConfig) ParserWithClaims(tokenStr string, claims jwt.Claims) (*jwt.Token, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg.parser.ParseWithClaims(
		tokenStr,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			return cfg.Signature(), nil
		},
	)
}

func initJWTConfig() *JWTConfig {
	sig := strings.TrimSpace(getEnv(envJWTSignature, ""))
	leeway := getEnvAsInt(envJWTLeeway, 1)
	validDuration := getEnvAsInt(envJWTValidDuration, 1)

	cfg := &JWTConfig{
		signature:     []byte(sig),
		leeway:        leeway,
		validDuration: validDuration,
	}

	cfg.parser = jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuedAt(),
		jwt.WithExpirationRequired(),
	)

	return cfg
}
