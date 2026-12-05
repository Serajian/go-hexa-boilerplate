package errs_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
)

var (
	errGameNotFound = errs.NotFound("game.not_found", "game not found")
	errUserNotFound = errs.NotFound("user.not_found", "user not found")
)

func TestWrappedSentinelStillMatchesItself(t *testing.T) {
	t.Parallel()
	cause := errors.New("sql: no rows in result set")

	err := fmt.Errorf("repository: %w", errGameNotFound.Wrap(cause))

	if !errors.Is(err, errGameNotFound) {
		t.Error("errors.Is(wrapped, sentinel) = false, want true")
	}
	if !errors.Is(err, cause) {
		t.Error("errors.Is(wrapped, cause) = false, want true")
	}
	if errors.Is(err, errUserNotFound) {
		t.Error("errors.Is matched a different sentinel of the same kind")
	}
}

func TestWrapDoesNotChangeTheSentinel(t *testing.T) {
	t.Parallel()
	_ = errGameNotFound.Wrap(errors.New("boom"))

	if errGameNotFound.Cause() != nil {
		t.Errorf("sentinel cause = %v, want nil", errGameNotFound.Cause())
	}
}

func TestWrapNilKeepsTheError(t *testing.T) {
	t.Parallel()
	if got := errGameNotFound.Wrap(nil); got != errGameNotFound {
		t.Errorf("Wrap(nil) = %v, want the sentinel itself", got)
	}
}

func TestKindOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want errs.Kind
	}{
		{name: "app error", err: errGameNotFound, want: errs.KindNotFound},
		{
			name: "wrapped app error",
			err:  fmt.Errorf("x: %w", errs.Conflict("", "dup")),
			want: errs.KindConflict,
		},
		{name: "foreign error is internal", err: errors.New("raw"), want: errs.KindInternal},
		{name: "nil is internal", err: nil, want: errs.KindInternal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := errs.KindOf(tc.err); got != tc.want {
				t.Errorf("KindOf = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestKindHTTPStatus(t *testing.T) {
	t.Parallel()
	tests := map[errs.Kind]int{
		errs.KindInternal:        http.StatusInternalServerError,
		errs.KindInvalid:         http.StatusBadRequest,
		errs.KindUnauthorized:    http.StatusUnauthorized,
		errs.KindForbidden:       http.StatusForbidden,
		errs.KindNotFound:        http.StatusNotFound,
		errs.KindConflict:        http.StatusConflict,
		errs.KindTooManyRequests: http.StatusTooManyRequests,
		errs.KindUnavailable:     http.StatusServiceUnavailable,
		errs.KindTimeout:         http.StatusGatewayTimeout,
		errs.Kind(200):           http.StatusInternalServerError,
	}
	for kind, want := range tests {
		if got := kind.HTTPStatus(); got != want {
			t.Errorf("%v.HTTPStatus() = %d, want %d", kind, got, want)
		}
	}
}

func TestCodeFallsBackToTheKind(t *testing.T) {
	t.Parallel()
	if got := errs.Invalid("", "bad body").Code(); got != "invalid" {
		t.Errorf("Code() without explicit code = %q, want %q", got, "invalid")
	}
	if got := errGameNotFound.Code(); got != "game.not_found" {
		t.Errorf("Code() = %q, want %q", got, "game.not_found")
	}
}

func TestErrorStringCarriesCodeMessageAndCause(t *testing.T) {
	t.Parallel()
	got := errGameNotFound.Wrap(errors.New("no rows")).Error()

	for _, part := range []string{"game.not_found", "game not found", "no rows"} {
		if !strings.Contains(got, part) {
			t.Errorf("Error() = %q, missing %q", got, part)
		}
	}
}

func TestWrapRecordsWhereItHappened(t *testing.T) {
	t.Parallel()
	err := errGameNotFound.Wrap(errors.New("no rows"))

	if !strings.Contains(err.StackTrace(), "errs_test.go") {
		t.Errorf("StackTrace() does not name the wrapping call site:\n%s", err.StackTrace())
	}
	if errGameNotFound.StackTrace() != "" {
		t.Errorf("unwrapped sentinel has a stack trace:\n%s", errGameNotFound.StackTrace())
	}
}
