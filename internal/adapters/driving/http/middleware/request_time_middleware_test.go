package middleware

import (
	"net/http"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"
)

func TestRequestTimeStampsWhenTheRequestArrived(t *testing.T) {
	t.Parallel()
	var (
		seen time.Time
		ok   bool
	)
	mux := route("GET /x", func(_ http.ResponseWriter, r *http.Request) {
		seen, ok = reqctx.ReceivedAt(r.Context())
	}, RequestTime())

	before := time.Now()
	get(mux, "/x")
	after := time.Now()

	if !ok || seen.Before(before) || seen.After(after) {
		t.Errorf("ReceivedAt = %v, %v; want a time between %v and %v", seen, ok, before, after)
	}
}
