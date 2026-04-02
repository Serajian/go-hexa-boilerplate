package httpclient_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/pkg/httpclient"

	"github.com/stretchr/testify/assert"
)

// User is a simple struct used for test JSON encoding/decoding.
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// TestGet_Success verifies that a GET request with query params
// is properly sent and the JSON response is decoded successfully.
func TestGet_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/users", r.URL.Path)
		assert.Equal(t, "true", r.URL.Query().Get("active"))
		_ = json.NewEncoder(w).Encode([]User{{ID: 1, Name: "Alice"}})
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	status, users, err := httpclient.DecodeJSON[[]User](
		ctx,
		client,
		http.MethodGet,
		"/users",
		map[string]string{"active": "true"},
		nil,
		nil,
	)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, 1, len(users))
	assert.Equal(t, "Alice", users[0].Name)
}

func TestPost_Put_Patch_Success(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		var u User
		_ = json.NewDecoder(r.Body).Decode(&u)
		u.ID = 100
		_ = json.NewEncoder(w).Encode(u)
	}
	srv := httptest.NewServer(http.HandlerFunc(handler))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch} {
		status, user, err := httpclient.DecodeJSON[User](
			ctx,
			client,
			method,
			"/users",
			nil,
			User{Name: "Bob"},
			nil,
		)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, status)
		assert.Equal(t, 100, user.ID)
		assert.Equal(t, "Bob", user.Name)
	}
}

func TestDelete_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	body, status, err := client.Delete(ctx, "/users/1", nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, status)
	assert.Empty(t, body)
}

func TestRetry_SuccessAfterFailure(t *testing.T) {
	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		callCount++
		if callCount == 1 {
			// first call fail
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		// second call success
		_ = json.NewEncoder(w).Encode(User{ID: 2, Name: "Retry"})
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	client.WithRetry(1, time.Millisecond*10)
	ctx := context.Background()

	status, user, err := httpclient.DecodeJSON[User](
		ctx,
		client,
		http.MethodGet,
		"/retry",
		nil,
		nil,
		nil,
	)
	assert.NoError(t, err)
	assert.Equal(t, 200, status)
	assert.Equal(t, "Retry", user.Name)
}

func TestDecodeJSON_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	_, _, err := httpclient.DecodeJSON[User](
		ctx,
		client,
		http.MethodGet,
		"/restricted",
		nil,
		nil,
		nil,
	)
	var httpErr *httpclient.HTTPError
	assert.True(t, errors.As(err, &httpErr))
	assert.Equal(t, 403, httpErr.Status)
	assert.Contains(t, httpErr.Body, "forbidden")
}

func TestDecodeJSON_UnmarshalError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`invalid-json`))
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	_, _, err := httpclient.DecodeJSON[User](ctx, client, http.MethodGet, "/broken", nil, nil, nil)
	assert.Error(t, err)
}

func TestBuildURL_Error(t *testing.T) {
	client := httpclient.NewClient("http://[::1]:namedport") // invalid baseURL
	ctx := context.Background()

	_, _, err := client.Get(ctx, "/users", nil, nil)
	assert.Error(t, err)
}

func TestSendJSON_BodyNil(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	_, status, err := client.Post(ctx, "/empty", nil, nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
}

func TestRequest_NetworkError(t *testing.T) {
	// server closed immediately
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	_, _, err := client.Get(ctx, "/down", nil, nil)
	assert.Error(t, err)
}

func TestBuildURL_QueryEncoding_SpecialChars(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "hello world!", r.URL.Query().Get("q"))
		assert.Equal(t, "a&b=c", r.URL.Query().Get("raw"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	_, status, err := client.Get(ctx, "/search", map[string]string{
		"q":   "hello world!",
		"raw": "a&b=c",
	}, nil)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
}

func TestBuildURL_MultipleQueryParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "1", q.Get("page"))
		assert.Equal(t, "20", q.Get("limit"))
		assert.Equal(t, "desc", q.Get("sort"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	_, status, err := client.Get(ctx, "/list", map[string]string{
		"page":  "1",
		"limit": "20",
		"sort":  "desc",
	}, nil)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
}

func TestBuildURL_EmptyQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.URL.RawQuery)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	_, status, err := client.Get(ctx, "/noquery", nil, nil)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
}

func TestBuildURL_QueryEncoding_Unicode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "سلام", r.URL.Query().Get("msg"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := httpclient.NewClient(srv.URL)
	ctx := context.Background()

	_, status, err := client.Get(ctx, "/unicode", map[string]string{
		"msg": "سلام",
	}, nil)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
}
