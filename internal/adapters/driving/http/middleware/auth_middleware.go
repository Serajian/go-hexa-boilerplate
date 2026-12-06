package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
)

// adminAuthorizer is the use case method this middleware calls.
type adminAuthorizer interface {
	AuthorizeAdmin(ctx context.Context, token string) error
}

// AdminOnly rejects a request that does not show the token of an admin.
func AdminOnly(uc adminAuthorizer) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := uc.AuthorizeAdmin(r.Context(), bearerToken(r)); err != nil {
				httpres.Err(w, r, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// bearerToken is the token in the header "Authorization: Bearer <token>", or ""
// when there is none.
func bearerToken(r *http.Request) string {
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}
