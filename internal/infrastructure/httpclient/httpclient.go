// Package httpclient calls other services over HTTP. A driven adapter holds one
// Client per external service and turns its Responses into the domain's
// entities and errors; nothing above the driven adapters sees this package.
package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/traceid"
)

// Client sends requests to one service. It is safe for concurrent use: nothing
// in it changes after New.
type Client struct {
	baseURL string
	header  http.Header
	http    *http.Client
	maxBody int64
}

// New returns a Client for the service at baseURL. headers are sent with every
// request (an API key, for instance); they are copied, so later changes to the
// map do not reach the Client.
func New(baseURL string, headers map[string]string) *Client {
	h := make(http.Header, len(headers))
	for k, v := range headers {
		h.Set(k, v)
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		header:  h,
		http: &http.Client{
			Timeout: requestTimeout,
			Transport: &http.Transport{
				Proxy:                 http.ProxyFromEnvironment,
				DialContext:           (&net.Dialer{Timeout: dialTimeout, KeepAlive: keepAlive}).DialContext,
				TLSHandshakeTimeout:   tlsHandshakeTimeout,
				ResponseHeaderTimeout: responseHeaderTimeout,
				ExpectContinueTimeout: expectContinueTimeout,
				IdleConnTimeout:       idleConnTimeout,
				MaxIdleConns:          maxIdleConns,
				MaxIdleConnsPerHost:   maxIdleConnsPerHost,
			},
		},
		maxBody: maxBodyBytes,
	}
}

// Request describes one call. Path is joined to the base URL; Body, when not
// nil, is sent as JSON.
type Request struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   any
}

// Response is what the service answered, whatever the status: telling a 404
// from a 503 is the driven adapter's job.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// DecodeJSON unmarshals the body into v; on failure the error shows the start
// of the body, so a broken reply can be seen in the log.
func (r Response) DecodeJSON(v any) error {
	if err := json.Unmarshal(r.Body, v); err != nil {
		snippet := r.Body
		if len(snippet) > bodySnippet {
			snippet = snippet[:bodySnippet]
		}
		return fmt.Errorf("decode %d response %q: %w", r.Status, snippet, err)
	}
	return nil
}

// errBodyTooLarge reports a response body over the Client's limit.
var errBodyTooLarge = errors.New("response body too large")

// Do sends req and reads the whole response. It fails only when no complete
// response arrives: the request cannot be built or sent, the context ends, or
// the body is too large. The trace id of ctx travels in the X-Trace-ID header.
func (c *Client) Do(ctx context.Context, req Request) (Response, error) {
	target := c.baseURL + req.Path
	if len(req.Query) > 0 {
		target += "?" + req.Query.Encode()
	}
	// the query is left out of errors: it may carry secrets
	where := req.Method + " " + c.baseURL + req.Path

	var body io.Reader
	if req.Body != nil {
		b, err := json.Marshal(req.Body)
		if err != nil {
			return Response{}, fmt.Errorf("%s: encode body: %w", where, err)
		}
		body = bytes.NewReader(b)
	}

	hreq, err := http.NewRequestWithContext(ctx, req.Method, target, body)
	if err != nil {
		return Response{}, fmt.Errorf("%s: %w", where, err)
	}
	hreq.Header = c.header.Clone()
	for k, vs := range req.Header {
		hreq.Header[k] = vs
	}
	if req.Body != nil {
		hreq.Header.Set("Content-Type", "application/json")
	}
	if id := traceid.Get(ctx); id != "" {
		hreq.Header.Set(traceid.HTTPHeader, id)
	}

	resp, err := c.http.Do(hreq)
	if err != nil {
		return Response{}, fmt.Errorf("%s: %w", where, err)
	}
	defer func() { _ = resp.Body.Close() }()

	b, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBody+1))
	if err != nil {
		return Response{}, fmt.Errorf("%s: read body: %w", where, err)
	}
	if int64(len(b)) > c.maxBody {
		return Response{}, fmt.Errorf("%s: %w (over %d bytes)", where, errBodyTooLarge, c.maxBody)
	}
	return Response{Status: resp.StatusCode, Header: resp.Header, Body: b}, nil
}
