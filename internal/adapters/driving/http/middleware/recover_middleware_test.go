package middleware

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/errs"

	"github.com/gin-gonic/gin"
)

func panicking(c *gin.Context) {
	ids := c.QueryArray("id")       // none sent
	c.String(http.StatusOK, ids[0]) // a real runtime panic: index out of range
}

func serve(r *gin.Engine, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestRecoverAnswersAPanicLikeAnyInternalError(t *testing.T) {
	t.Parallel()
	r := gin.New()
	r.Use(Recover())
	r.GET("/boom", panicking)

	w := serve(r, "/boom")

	var body httpres.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q is not the JSON error response: %v", w.Body.String(), err)
	}
	if w.Code != http.StatusInternalServerError || body.Error.Code != string(errPanic.Code()) {
		t.Errorf("status %d code %q, want 500 and %q", w.Code, body.Error.Code, errPanic.Code())
	}
	if strings.Contains(w.Body.String(), "index out of range") {
		t.Errorf("body %q leaks the panic value to the client", w.Body.String())
	}
}

func TestRecoverHandsThePanicToFailureLogWithTheStackOfThePanic(t *testing.T) {
	t.Parallel()
	spy := &spyReporter{}
	r := gin.New()
	r.Use(FailureLog(spy), Recover())
	r.GET("/boom", panicking)

	serve(r, "/boom")

	if len(spy.ops) != 1 || spy.ops[0] != "GET /boom" {
		t.Fatalf("reported ops %v, want one: GET /boom", spy.ops)
	}
	e, ok := errs.As(spy.errs[0])
	if !ok || !errors.Is(e, errPanic) {
		t.Fatalf("reported %v, want an error matching errPanic", spy.errs[0])
	}
	if !strings.Contains(e.Error(), "index out of range") {
		t.Errorf("reported %q, want the panic value in the cause", e.Error())
	}
	if !strings.Contains(e.StackTrace(), "recover_middleware_test.go") {
		t.Errorf("stack does not reach the panicking handler:\n%s", e.StackTrace())
	}
}

func TestRecoverLetsMetricsCountThePanicAsAServerError(t *testing.T) {
	t.Parallel()
	spy := &spyRecorder{}
	r := gin.New()
	r.Use(MetricsHTTP(spy), Recover())
	r.GET("/boom", panicking)

	serve(r, "/boom")

	if len(spy.statuses) != 1 || spy.statuses[0] != "500" {
		t.Errorf("metrics recorded %v, want one request with status 500", spy.statuses)
	}
}

func TestRecoverRepanicsErrAbortHandler(t *testing.T) {
	t.Parallel()
	r := gin.New()
	r.Use(Recover())
	r.GET("/abort", func(*gin.Context) { panic(http.ErrAbortHandler) })

	defer func() {
		if got := recover(); got != http.ErrAbortHandler { //nolint:errorlint // the panic value itself
			t.Errorf("recovered %v, want http.ErrAbortHandler panicked on to net/http", got)
		}
	}()
	serve(r, "/abort")
}

func TestRecoverNeitherAnswersNorReportsAClientThatHungUp(t *testing.T) {
	t.Parallel()
	spy := &spyReporter{}
	r := gin.New()
	r.Use(FailureLog(spy), Recover())
	r.GET("/gone", func(*gin.Context) {
		panic(&net.OpError{Op: "write", Err: os.NewSyscallError("write", syscall.EPIPE)})
	})

	w := serve(r, "/gone")

	if w.Body.Len() != 0 || len(spy.ops) != 0 {
		t.Errorf(
			"body %q reports %v, want nothing written and nothing reported",
			w.Body.String(),
			spy.ops,
		)
	}
}

func TestRecoverAndReportReportsAPanicNoInnerRecoverCaught(t *testing.T) {
	t.Parallel()
	spy := &spyReporter{}
	r := gin.New()
	r.Use(RecoverAndReport(spy), func(*gin.Context) { panic("middleware bug") })
	r.GET("/page", func(c *gin.Context) { c.Status(http.StatusOK) })

	w := serve(r, "/page")

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", w.Code)
	}
	if len(spy.ops) != 1 || spy.ops[0] != "GET /page" || !errors.Is(spy.errs[0], errPanic) {
		t.Fatalf("reported %v %v, want one errPanic for GET /page", spy.ops, spy.errs)
	}
	if !strings.Contains(spy.errs[0].Error(), "middleware bug") {
		t.Errorf("reported %q, want the panic value, even one that is not an error", spy.errs[0])
	}
}

func TestAPanicInAnAPIHandlerIsReportedOnceWithBothLayersInPlace(t *testing.T) {
	t.Parallel()
	spy := &spyReporter{}
	r := gin.New()
	r.Use(RecoverAndReport(spy))
	api := r.Group("/api", FailureLog(spy), Recover())
	api.GET("/boom", panicking)

	serve(r, "/api/boom")

	if len(spy.ops) != 1 {
		t.Errorf("reported %v, want the panic reported exactly once", spy.ops)
	}
}
