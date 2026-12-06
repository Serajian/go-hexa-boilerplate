package api

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/auth"
)

type spyAuth struct{ spy }

func (s *spyAuth) Login(ctx context.Context, in auth.LoginInput) (string, error) {
	return "a-token", s.record(ctx, "Login", in)
}

func TestLoginAnswersTheTokenOfTheUseCase(t *testing.T) {
	t.Parallel()
	uc := &spyAuth{}

	got := send(t, NewAuthHandler(uc), http.MethodPost, "/login",
		`{"username":"ali","password":"secret"}`)

	want := []call{{
		testTraceID, "Login", []any{auth.LoginInput{Username: "ali", Password: "secret"}},
	}}
	if !reflect.DeepEqual(uc.calls, want) {
		t.Errorf("the use case got %+v, want %+v", uc.calls, want)
	}
	data := fromJSON(t, `{"token":"a-token"}`)
	if got.status != http.StatusOK || !reflect.DeepEqual(got.Data, data) {
		t.Errorf("login answered %+v, want status 200 and data %v", got, data)
	}
}

func TestLoginRefusesABadBodyWithoutAskingTheUseCase(t *testing.T) {
	t.Parallel()
	for _, body := range []string{
		"", "{", `{"username":"ali"}`, `{"password":"secret"}`, `{"username":7,"password":"secret"}`,
	} {
		uc := &spyAuth{}

		got := send(t, NewAuthHandler(uc), http.MethodPost, "/login", body)

		if got.status != http.StatusBadRequest || got.Error.Code != "request.invalid_body" {
			t.Errorf("body %q answered %+v, want 400 request.invalid_body", body, got)
		}
		if len(uc.calls) > 0 {
			t.Errorf("body %q reached the use case: %+v", body, uc.calls)
		}
	}
}

func TestLoginAnswersTheErrorOfTheUseCase(t *testing.T) {
	t.Parallel()
	uc := &spyAuth{spy{err: errs.Unauthorized("test.refused", "")}}

	got := send(t, NewAuthHandler(uc), http.MethodPost, "/login",
		`{"username":"ali","password":"wrong"}`)

	if got.status != http.StatusUnauthorized || got.Error.Code != "test.refused" ||
		got.Data != nil {
		t.Errorf("login answered %+v, want only 401 test.refused", got)
	}
}
