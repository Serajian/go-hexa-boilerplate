package auth

import (
	"context"
	"strings"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/config"
	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/Serajian/go-hexa-boilerplate/pkg/traceid"

	"github.com/golang-jwt/jwt/v5"
)

type jwtClaim[T any] struct {
	Data T `json:"data"`
	jwt.RegisteredClaims
}

// GenerateJWT creates a signed HS256 JWT containing `data` under "data"
func GenerateJWT[T any](ctx context.Context, data T) (string, string, error) {
	jwtCfg := config.JWT()

	now := time.Now().UTC()
	claims := jwtClaim[T]{
		Data: data,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    jwtCfg.Issuer(),
			Subject:   jwtCfg.AccessToken(),
			Audience:  nil,
			ExpiresAt: jwt.NewNumericDate(now.Add(jwtCfg.ValidDuration())),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        traceid.Get(ctx),
		},
	}

	token := jwt.NewWithClaims(jwtCfg.SigningMethod(), claims)

	signed, err := token.SignedString(jwtCfg.Signature())
	if err != nil {
		logger.From(ctx).Error(err.Error())
		return "", "failed to sign token", errs.InternalErr("failed to sign jwt")
	}

	return signed, "", nil
}

// ExtractDataFromValidBearerToken parses a "Bearer <JWT>", validates the token
// (signature/algorithm, expiration, required claims), enforces a maximum token age, and returns
// the embedded user data on success.
//
// On failure, it returns errs.ErrUnauthorized along with a human-readable message and nil user.
func ExtractDataFromValidBearerToken[T any](
	ctx context.Context,
	authorization string,
) (*T, string, error) {
	// check format (Bearer <token>)
	fields := strings.Fields(authorization)
	if len(fields) != 2 || fields[0] != "Bearer" || fields[1] == "" {
		return nil, "Invalid authorization header format", errs.UnauthorizedErr(
			"invalid authorization header",
		)
	}

	tokenString := fields[1]
	claims := &jwtClaim[T]{}

	_, err := config.JWT().ParserWithClaims(tokenString, claims)
	if err != nil {
		logger.From(ctx).Error(err.Error())
		return nil, "Invalid token", errs.UnauthorizedErr("invalid token")
	}

	if claims.Issuer != config.JWT().Issuer() {
		logger.From(ctx).Error("invalid issuer")
		return nil, "Invalid token", errs.UnauthorizedErr("invalid token")
	}

	if claims.Subject != config.JWT().AccessToken() {
		logger.From(ctx).Error("Invalid token subject")
		return nil, "Invalid token", errs.UnauthorizedErr("invalid token")
	}

	if claims.IssuedAt == nil {
		logger.From(ctx).Error("issued_at in token is nil")
		return nil, "Invalid token", errs.UnauthorizedErr("invalid token")
	}

	now := time.Now().UTC()
	iat := claims.IssuedAt.Time

	if iat.After(now.Add(config.JWT().Leeway())) {
		return nil, "Token issued in the future", errs.UnauthorizedErr("invalid token")
	}
	if now.Sub(iat) > config.JWT().ValidDuration() {
		return nil, "Token is too old", errs.UnauthorizedErr("invalid token")
	}

	return &claims.Data, "", nil
}
