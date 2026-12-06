package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
)

// spyAuthorizer answers err and keeps the token it was asked about.
type spyAuthorizer struct {
	err   error
	token string
}

func (s *spyAuthorizer) AuthorizeAdmin(_ context.Context, token string) error {
	s.token = token
	return s.err
}

// knock sends a request, with this Authorization header, to a handler behind
// AdminOnly; it reports the answer and whether the handler was reached.
func knock(uc adminAuthorizer, header string) (status int, reached bool) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if header != "" {
		r.Header.Set("Authorization", header)
	}
	w := httptest.NewRecorder()
	route("/", func(http.ResponseWriter, *http.Request) { reached = true }, AdminOnly(uc)).
		ServeHTTP(w, r)
	return w.Code, reached
}

func TestAdminOnlyLetsARequestThroughOnlyWhenTheUseCaseDoes(t *testing.T) {
	t.Parallel()
	for want, err := range map[int]error{
		http.StatusOK:                  nil,
		http.StatusUnauthorized:        errs.Unauthorized("", ""),
		http.StatusForbidden:           errs.Forbidden("", ""),
		http.StatusInternalServerError: errs.Internal("", ""),
	} {
		status, reached := knock(&spyAuthorizer{err: err}, "Bearer abc")
		if status != want || reached != (err == nil) {
			t.Errorf("when the use case answers %v: status %d, reached %v; want %d, %v",
				err, status, reached, want, err == nil)
		}
	}
}

func TestAdminOnlyReadsTheBearerToken(t *testing.T) {
	t.Parallel()
	for header, want := range map[string]string{
		"Bearer abc":    "abc",
		"bearer abc":    "abc",
		"Bearer   abc ": "abc",
		"":              "",
		"abc":           "",
		"Bearer":        "",
		"Bearer ":       "",
		"Bearerabc":     "",
		"Basic abc":     "",
		"Basic Bearer":  "",
	} {
		spy := &spyAuthorizer{token: "not asked"}
		knock(spy, header)
		if spy.token != want {
			t.Errorf("Authorization %q gave token %q, want %q", header, spy.token, want)
		}
	}
}
