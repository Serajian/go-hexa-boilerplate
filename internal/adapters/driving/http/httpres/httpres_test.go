package httpres

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"
	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
)

type errBody struct {
	Metadata struct {
		StatusCode int `json:"status_code"`
	} `json:"metadata"`
	Error struct {
		Code    string `json:"code"`
		Reason  string `json:"reason"`
		Message string `json:"message"`
	} `json:"error"`
}

func sendErr(t *testing.T, err error) (int, errBody, string) {
	t.Helper()
	w := httptest.NewRecorder()

	Err(w, httptest.NewRequest(http.MethodGet, "/x", nil), err)

	var b errBody
	if jerr := json.Unmarshal(w.Body.Bytes(), &b); jerr != nil {
		t.Fatalf("unmarshal %q: %v", w.Body.String(), jerr)
	}
	return w.Code, b, w.Body.String()
}

func TestErrAnswersWithTheErrorsStatusCodeReasonAndMessage(t *testing.T) {
	t.Parallel()
	sentinel := errs.NotFound("game.not_found", "game not found")
	err := fmt.Errorf("usecase: %w", sentinel.Wrap(errors.New("sql: no rows")))

	status, b, _ := sendErr(t, err)

	if status != http.StatusNotFound || b.Metadata.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, metadata.status_code = %d, want 404", status, b.Metadata.StatusCode)
	}
	if b.Error.Code != "game.not_found" {
		t.Errorf("error.code = %q, want %q", b.Error.Code, "game.not_found")
	}
	if b.Error.Reason != "not_found" {
		t.Errorf("error.reason = %q, want %q", b.Error.Reason, "not_found")
	}
	if b.Error.Message != "game not found" {
		t.Errorf("error.message = %q, want %q", b.Error.Message, "game not found")
	}
}

func TestErrNeverSendsTheCauseToTheClient(t *testing.T) {
	t.Parallel()
	err := errs.Internal("game.internal", "game internal error").
		Wrap(errors.New("pq: password authentication failed"))

	_, _, raw := sendErr(t, err)

	if strings.Contains(raw, "pq:") {
		t.Errorf("response leaks the cause: %s", raw)
	}
}

func TestErrTreatsAForeignErrorAsInternalWithAGenericMessage(t *testing.T) {
	t.Parallel()
	for name, err := range map[string]error{
		"foreign": errors.New("dial tcp 10.0.0.1:5432: connection refused"),
		"nil":     nil,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			status, b, raw := sendErr(t, err)

			if status != http.StatusInternalServerError {
				t.Errorf("status = %d, want 500", status)
			}
			if b.Error.Code != "internal" || b.Error.Reason != "internal" {
				t.Errorf("error = %+v, want code and reason %q", b.Error, "internal")
			}
			if b.Error.Message == "" || strings.Contains(raw, "10.0.0.1") {
				t.Errorf("want a generic, non-empty message, got %s", raw)
			}
		})
	}
}

// keeper is a response writer that keeps the error, as middleware's recorder does.
type keeper struct {
	*httptest.ResponseRecorder
	kept error
}

func (k *keeper) KeepError(err error) { k.kept = err }

func TestErrHandsTheErrorToAWriterThatKeepsIt(t *testing.T) {
	t.Parallel()
	err := errs.Internal("game.internal", "game internal error").Wrap(errors.New("boom"))
	w := &keeper{ResponseRecorder: httptest.NewRecorder()}

	Err(w, httptest.NewRequest(http.MethodGet, "/x", nil), err)

	if !errors.Is(w.kept, err) {
		t.Errorf("kept %v, want the error answered, for FailureLog", w.kept)
	}
}

func TestStatusOfMapsEveryKind(t *testing.T) {
	t.Parallel()
	tests := map[errs.Kind]int{
		errs.KindInternal:         http.StatusInternalServerError,
		errs.KindInvalid:          http.StatusBadRequest,
		errs.KindUnauthorized:     http.StatusUnauthorized,
		errs.KindForbidden:        http.StatusForbidden,
		errs.KindNotFound:         http.StatusNotFound,
		errs.KindConflict:         http.StatusConflict,
		errs.KindTooManyRequests:  http.StatusTooManyRequests,
		errs.KindUnavailable:      http.StatusServiceUnavailable,
		errs.KindTimeout:          http.StatusGatewayTimeout,
		errs.KindMethodNotAllowed: http.StatusMethodNotAllowed,
		errs.Kind(200):            http.StatusInternalServerError,
	}
	for kind, want := range tests {
		if got := statusOf(kind); got != want {
			t.Errorf("statusOf(%v) = %d, want %d", kind, got, want)
		}
	}
}

type respMeta struct {
	Metadata struct {
		RequestTime  string  `json:"request_time"`
		ResponseTime string  `json:"response_time"`
		DurationMS   float64 `json:"duration_ms"`
	} `json:"metadata"`
}

func decodeMeta(t *testing.T, body []byte) respMeta {
	t.Helper()
	var r respMeta
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return r
}

// With the request-start time stamped (as middleware.RequestTime does), the metadata
// carries request_time, response_time, and a non-empty request→response duration.
func TestMetadataTiming_WithReceivedAt(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/x", nil)
	r = r.WithContext(reqctx.SetReceivedAt(r.Context(), time.Now().Add(-30*time.Millisecond)))

	OK(w, r, map[string]int{"a": 1}, "ok")

	m := decodeMeta(t, w.Body.Bytes()).Metadata
	if m.RequestTime == "" || m.ResponseTime == "" || m.DurationMS <= 0 {
		t.Fatalf("want all timing fields set with a positive duration, got %+v", m)
	}
}

// Without a stamped start time, response_time is still set but request_time and
// duration are empty (graceful, not a wrong value).
func TestMetadataTiming_WithoutReceivedAt(t *testing.T) {
	w := httptest.NewRecorder()

	Err(w, httptest.NewRequest("GET", "/x", nil), nil)

	m := decodeMeta(t, w.Body.Bytes()).Metadata
	if m.ResponseTime == "" {
		t.Fatal("response_time must always be set")
	}
	if m.RequestTime != "" || m.DurationMS != 0 {
		t.Fatalf(
			"request_time/duration_ms must be empty/zero without a start, got %q/%v",
			m.RequestTime,
			m.DurationMS,
		)
	}
}
