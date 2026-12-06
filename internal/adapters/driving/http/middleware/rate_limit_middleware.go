package middleware

import (
	"context"
	"net"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
)

// admitter is the use case method this middleware calls.
type admitter interface {
	Admit(ctx context.Context, clientIP string) error
}

// RateLimit rejects a request the rate-limit use case does not admit.
func RateLimit(uc admitter) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := uc.Admit(r.Context(), clientIP(r)); err != nil {
				httpres.Err(w, r, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// clientIP is the address the connection came from. Forwarded headers are not
// trusted: any client can set them.
// shortcut: behind a proxy every client shares the proxy's address; read the
// proxy's header once the trusted proxies are configured.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
