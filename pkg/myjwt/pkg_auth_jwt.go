package myjwt

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrSign          = errors.New("myjwt: sign token")
	ErrInvalidHeader = errors.New("myjwt: invalid authorization header")
	ErrInvalidToken  = errors.New("myjwt: invalid token")
)

type jwtClaim[T any] struct {
	Data T `json:"data"`
	jwt.RegisteredClaims
}

// GenerateJWT creates a signed HS256 JWT containing `data` under "data"
func GenerateJWT[T any](ctx context.Context, cfg Config, data T) (string, string, error) {
	now := time.Now().UTC()
	claims := jwtClaim[T]{
		Data: data,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    cfg.Issuer,
			Subject:   AccessKey,
			Audience:  nil,
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.ValidDuration)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        uuid.NewString(), // jti: unique per token
		},
	}

	token := jwt.NewWithClaims(signingMethod, claims)

	signed, err := token.SignedString(cfg.Signature)
	if err != nil {
		logger.From(ctx).Error(err.Error())
		return "", "failed to sign token", fmt.Errorf("%w: %w", ErrSign, err)
	}

	return signed, "", nil
}

// ExtractDataFromValidBearerToken parses a "Bearer <JWT>", validates the token
// (signature/algorithm, expiration, required claims), enforces a maximum token age, and returns
// the embedded user data on success.
//
// On failure, it returns ErrInvalidHeader or ErrInvalidToken along with a human-readable message and nil user.
func ExtractDataFromValidBearerToken[T any](
	ctx context.Context,
	cfg Config,
	authorization string,
) (*T, string, error) {
	// check format (Bearer <token>)
	fields := strings.Fields(authorization)
	if len(fields) != 2 || fields[0] != "Bearer" || fields[1] == "" {
		return nil, "Invalid authorization header format", ErrInvalidHeader
	}

	tokenString := fields[1]
	claims := &jwtClaim[T]{}

	invalidTokenStr := "invalid token"
	_, err := cfg.parser().ParseWithClaims(tokenString, claims, cfg.keyFunc)
	if err != nil {
		logger.From(ctx).Error(err.Error())
		return nil, invalidTokenStr, ErrInvalidToken
	}

	if claims.Issuer != cfg.Issuer {
		logger.From(ctx).Error("invalid issuer")
		return nil, invalidTokenStr, ErrInvalidToken
	}

	if claims.Subject != AccessKey {
		logger.From(ctx).Error("Invalid token subject")
		return nil, invalidTokenStr, ErrInvalidToken
	}

	if claims.IssuedAt == nil {
		logger.From(ctx).Error("issued_at in token is nil")
		return nil, invalidTokenStr, ErrInvalidToken
	}

	now := time.Now().UTC()
	iat := claims.IssuedAt.Time

	if iat.After(now.Add(cfg.Leeway)) {
		return nil, "Token issued in the future", ErrInvalidToken
	}
	if now.Sub(iat) > cfg.ValidDuration {
		return nil, "Token is too old", ErrInvalidToken
	}

	return &claims.Data, "", nil
}
