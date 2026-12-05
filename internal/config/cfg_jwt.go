package config

import (
	"strings"
	"time"
)

// JWTConfig holds the env-provided JWT settings; infrastructure/jwt checks them
// when it is built and keeps the fixed ones (signing method) in its const.go.
type JWTConfig struct {
	Signature     []byte
	Issuer        string
	Leeway        time.Duration
	ValidDuration time.Duration
}

func initJWTConfig(issuer string) *JWTConfig {
	return &JWTConfig{
		Signature:     []byte(strings.TrimSpace(getEnv(envJWTSignature, ""))),
		Issuer:        issuer,
		Leeway:        time.Duration(getEnvAsInt(envJWTLeeway, 1)) * time.Minute,
		ValidDuration: time.Duration(getEnvAsInt(envJWTValidDuration, 1)) * time.Hour,
	}
}
