package middleware

import (
	"net/http"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"
)

// RequestTime stamps the moment the request arrived on its context; httpres
// reports it as request_time and the duration. Register it early, so the
// duration covers the whole chain.
func RequestTime() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(reqctx.SetReceivedAt(r.Context(), time.Now())))
		})
	}
}
