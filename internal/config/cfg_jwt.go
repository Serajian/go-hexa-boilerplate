package config

import (
	"errors"
	"strings"
	"time"
)

// JWTConfig holds the env-provided JWT settings; the fixed ones (signing
// method, claim keys) live in pkg/myjwt.
type JWTConfig struct {
	Signature     []byte
	Issuer        string
	Leeway        time.Duration
	ValidDuration time.Duration
}

func (cfg *JWTConfig) Validate() error {
	if len(cfg.Signature) == 0 {
		return errors.New("jwt signature is empty")
	}
	if cfg.Leeway < 0 {
		return errors.New("jwt leeway is invalid")
	}
	if cfg.ValidDuration <= 0 {
		return errors.New("jwt valid duration is invalid")
	}
	return nil
}

func initJWTConfig(issuer string) *JWTConfig {
	return &JWTConfig{
		Signature:     []byte(strings.TrimSpace(getEnv(envJWTSignature, ""))),
		Issuer:        issuer,
		Leeway:        time.Duration(getEnvAsInt(envJWTLeeway, 1)) * time.Minute,
		ValidDuration: time.Duration(getEnvAsInt(envJWTValidDuration, 1)) * time.Hour,
	}
}
