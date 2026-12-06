package httpclient

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

// newTestClient points a Client at a local TLS server, as production talks TLS.
// The base URL ends in a slash to check it joins cleanly with the path.
func newTestClient(t *testing.T, headers map[string]string, h http.HandlerFunc) *Client {
	t.Helper()
	ts := httptest.NewTLSServer(h)
	t.Cleanup(ts.Close)
	c := New(ts.URL+"/", headers)
	c.http = ts.Client()
	return c
}

func TestDoSendsTheRequestWithAllItsHeaders(t *testing.T) {
	t.Parallel()
	var got *http.Request
	c := newTestClient(
		t,
		map[string]string{"X-Api-Key": "k1"},
		func(_ http.ResponseWriter, r *http.Request) { got = r },
	)

	_, err := c.Do(traceid.Set(context.Background(), "trace-7"), Request{
		Method: http.MethodDelete,
		Path:   "/things/1",
		Query:  url.Values{"force": {"true"}},
		Header: http.Header{"X-Request-Only": {"r1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != http.MethodDelete || got.URL.Path != "/things/1" ||
		got.URL.RawQuery != "force=true" {
		t.Errorf(
			"server got %s %s?%s; want DELETE /things/1?force=true",
			got.Method,
			got.URL.Path,
			got.URL.RawQuery,
		)
	}
	for name, want := range map[string]string{"X-Api-Key": "k1", "X-Request-Only": "r1", traceid.HTTPHeader: "trace-7"} {
		if v := got.Header.Get(name); v != want {
			t.Errorf("header %s = %q; want %q", name, v, want)
		}
	}
}

func TestDoReturnsANon2xxResponseRatherThanAnError(t *testing.T) {
	t.Parallel()
	c := newTestClient(t, nil, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "3")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, "busy")
	})

	resp, err := c.Do(context.Background(), Request{Method: http.MethodGet, Path: "/"})
	if err != nil {
		t.Fatalf("want the 503 as a response, got error %v", err)
	}
	if resp.Status != http.StatusServiceUnavailable || string(resp.Body) != "busy" ||
		resp.Header.Get("Retry-After") != "3" {
		t.Errorf(
			"got %d %q Retry-After=%q; want 503 \"busy\" Retry-After=3",
			resp.Status,
			resp.Body,
			resp.Header.Get("Retry-After"),
		)
	}
}

func TestDoSendsTheBodyAsJSONAndDecodeJSONReadsTheReply(t *testing.T) {
	t.Parallel()
	var sent, contentType string
	c := newTestClient(t, nil, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		sent, contentType = string(b), r.Header.Get("Content-Type")
		_, _ = io.WriteString(w, `{"id":42}`)
	})

	resp, err := c.Do(
		context.Background(),
		Request{Method: http.MethodPost, Path: "/things", Body: map[string]int{"n": 1}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if sent != `{"n":1}` || contentType != "application/json" {
		t.Errorf("server got %q as %q; want %q as application/json", sent, contentType, `{"n":1}`)
	}
	var out struct{ ID int }
	if err := resp.DecodeJSON(&out); err != nil || out.ID != 42 {
		t.Errorf("DecodeJSON = %+v, %v; want ID 42, nil", out, err)
	}
}

func TestDecodeJSONFailsAndShowsTheBodyWhenItIsNotJSON(t *testing.T) {
	t.Parallel()
	resp := Response{Status: http.StatusOK, Body: []byte("<html>oops</html>")}

	var out struct{}
	err := resp.DecodeJSON(&out)
	if err == nil || !strings.Contains(err.Error(), "<html>oops</html>") {
		t.Errorf("DecodeJSON error = %v; want one that shows the body", err)
	}
}

func TestDoFailsWhenTheResponseIsLargerThanTheLimit(t *testing.T) {
	t.Parallel()
	c := newTestClient(t, nil, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, strings.Repeat("x", 11))
	})
	c.maxBody = 10

	if _, err := c.Do(
		context.Background(),
		Request{Method: http.MethodGet, Path: "/big"},
	); err == nil {
		t.Error("want an error for a body over the limit, got nil")
	}
}

func TestHeadersCannotBeChangedThroughTheMapGivenToNew(t *testing.T) {
	t.Parallel()
	var seen string
	headers := map[string]string{"X-Api-Key": "k1"}
	c := newTestClient(
		t,
		headers,
		func(_ http.ResponseWriter, r *http.Request) { seen = r.Header.Get("X-Api-Key") },
	)
	headers["X-Api-Key"] = "changed"

	if _, err := c.Do(
		context.Background(),
		Request{Method: http.MethodGet, Path: "/"},
	); err != nil {
		t.Fatal(err)
	}
	if seen != "k1" {
		t.Errorf("server saw api key %q; want %q, the value given to New", seen, "k1")
	}
}
