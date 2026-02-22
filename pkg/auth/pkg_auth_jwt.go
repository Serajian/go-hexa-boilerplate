package auth

import (
	"context"
	"strings"
	"time"

	"boilerplate/config"
	"boilerplate/pkg/apperror"
	"boilerplate/pkg/logger"

	"github.com/golang-jwt/jwt/v5"
)

type jwtClaim[T any] struct {
	Data T `json:"data"`
	jwt.RegisteredClaims
}

// ExtractDataFromValidBearerToken parses a "Bearer <JWT>", validates the token
// (signature/algorithm, expiration, required claims), enforces a maximum token age, and returns
// the embedded user data on success.
//
// On failure, it returns apperror.ErrUnauthorized along with a human-readable message and nil user.
func ExtractDataFromValidBearerToken[T any](
	ctx context.Context,
	authorization string,
) (*T, string, error) {
	// check format (Bearer <token>)
	fields := strings.Fields(authorization)
	if len(fields) != 2 || fields[0] != "Bearer" || fields[1] == "" {
		return nil, "Invalid authorization header format", apperror.ErrUnauthorized
	}

	tokenString := fields[1]
	claims := &jwtClaim[T]{}

	_, err := config.JWT().ParserWithClaims(tokenString, claims)
	if err != nil {
		logger.From(ctx).Error(err.Error())
		return nil, "Invalid token", apperror.ErrUnauthorized
	}

	if claims.IssuedAt == nil {
		return nil, "Token missing issued time", apperror.ErrUnauthorized
	}

	now := time.Now().UTC()
	iat := claims.IssuedAt.Time

	if iat.After(now.Add(config.JWT().Leeway())) {
		return nil, "Token issued in the future", apperror.ErrUnauthorized
	}
	if now.Sub(iat) > config.JWT().ValidDuration() {
		return nil, "Token is too old", apperror.ErrUnauthorized
	}

	return &claims.Data, "", nil
}
