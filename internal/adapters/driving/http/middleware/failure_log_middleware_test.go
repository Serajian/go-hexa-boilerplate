package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/errs"

	"github.com/gin-gonic/gin"
)

// spyReporter records the failures the middleware reports.
type spyReporter struct {
	ops  []string
	errs []error
}

func (s *spyReporter) RequestFailed(_ context.Context, op string, err error) {
	s.ops = append(s.ops, op)
	s.errs = append(s.errs, err)
}

func serveFailure(t *testing.T, spy *spyReporter, path string, handler gin.HandlerFunc) {
	t.Helper()
	r := gin.New()
	r.Use(FailureLog(spy))
	r.GET(path, handler)
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
}

func TestFailureLogReportsAnInternalErrorWithItsCause(t *testing.T) {
	t.Parallel()
	spy := &spyReporter{}
	cause := errors.New("db down")

	serveFailure(t, spy, "/games", func(c *gin.Context) {
		httpres.Err(c, errs.Internal("game.internal", "internal").Wrap(cause))
	})

	if len(spy.ops) != 1 || spy.ops[0] != "GET /games" {
		t.Fatalf("reported ops %v, want [\"GET /games\"]", spy.ops)
	}
	if !errors.Is(spy.errs[0], cause) {
		t.Errorf("reported error %v, want one carrying %v", spy.errs[0], cause)
	}
}

func TestFailureLogIgnoresClientErrors(t *testing.T) {
	t.Parallel()
	spy := &spyReporter{}

	serveFailure(t, spy, "/games", func(c *gin.Context) {
		httpres.Err(c, errs.Invalid("game.invalid", "bad input"))
	})

	if len(spy.ops) != 0 {
		t.Errorf("reported %v for a 400, want nothing", spy.ops)
	}
}

func TestFailureLogIgnoresSuccess(t *testing.T) {
	t.Parallel()
	spy := &spyReporter{}

	serveFailure(t, spy, "/games", func(c *gin.Context) { c.Status(http.StatusOK) })

	if len(spy.ops) != 0 {
		t.Errorf("reported %v for a 200, want nothing", spy.ops)
	}
}
