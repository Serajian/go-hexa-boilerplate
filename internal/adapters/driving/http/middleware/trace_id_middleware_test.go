package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
	"github.com/gin-gonic/gin"
)

// serve runs the middleware in front of a handler that records the trace id it
// sees in the request context.
func serve(t *testing.T, header string) (seen, echoed string) {
	t.Helper()
	r := gin.New()
	r.Use(TraceID())
	r.GET("/x", func(c *gin.Context) { seen = traceid.Get(c.Request.Context()) })

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if header != "" {
		req.Header.Set(traceid.HTTPHeader, header)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return seen, w.Header().Get(traceid.HTTPHeader)
}

func TestTraceIDReusesTheIncomingHeaderAndEchoesIt(t *testing.T) {
	t.Parallel()
	seen, echoed := serve(t, "upstream-42")

	if seen != "upstream-42" || echoed != "upstream-42" {
		t.Errorf("context %q, response header %q, want both %q", seen, echoed, "upstream-42")
	}
}

func TestTraceIDGeneratesOneWhenNoneArrives(t *testing.T) {
	t.Parallel()
	seen, echoed := serve(t, "")

	if seen == "" || seen != echoed {
		t.Errorf("context %q, response header %q, want the same non-empty id", seen, echoed)
	}
}
