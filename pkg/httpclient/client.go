package httpclient

import (
	"context"
	"net/http"
	"time"
)

// Client wraps http.Client with extra features (baseURL, headers, retries).
type Client struct {
	baseURL    string
	headers    map[string]string
	httpClient *http.Client
	retries    int
	backoff    time.Duration
}

// NewClient creates a new HTTP client with sensible defaults.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		headers: make(map[string]string),
		httpClient: &http.Client{
			Timeout: time.Second * 30,
		},
		retries: 3,
		backoff: time.Second * 2,
	}
}

// SetHeader sets a default header for the client (applies to all requests).
func (c *Client) SetHeader(key, value string) {
	c.headers[key] = value
}

// WithRetry configures retry count and backoff duration.
func (c *Client) WithRetry(count int, backoff time.Duration) {
	c.retries = count
	c.backoff = backoff
}

// ---------- Public Methods ---------

// Get performs an HTTP GET request to the specified endpoint.
// It returns the response body, status code, and any error encountered.
func (c *Client) Get(
	ctx context.Context,
	endpoint string,
	query, headers map[string]string,
) ([]byte, int, error) {
	return c.request(ctx, http.MethodGet, endpoint, nil, query, headers)
}

// Post performs an HTTP POST request with a JSON body to the specified endpoint.
// It returns the response body, status code, and any error encountered.
func (c *Client) Post(
	ctx context.Context,
	endpoint string,
	body interface{},
	query, headers map[string]string,
) ([]byte, int, error) {
	return c.sendJSON(ctx, http.MethodPost, endpoint, body, query, headers)
}

// Put performs an HTTP PUT request with a JSON body to the specified endpoint.
// It returns the response body, status code, and any error encountered.
func (c *Client) Put(
	ctx context.Context,
	endpoint string,
	body interface{},
	query, headers map[string]string,
) ([]byte, int, error) {
	return c.sendJSON(ctx, http.MethodPut, endpoint, body, query, headers)
}

// Patch performs an HTTP PATCH request with a JSON body to the specified endpoint.
// It returns the response body, status code, and any error encountered.
func (c *Client) Patch(
	ctx context.Context,
	endpoint string,
	body interface{},
	query, headers map[string]string,
) ([]byte, int, error) {
	return c.sendJSON(ctx, http.MethodPatch, endpoint, body, query, headers)
}

// Delete performs an HTTP DELETE request to the specified endpoint.
// It returns the response body, status code, and any error encountered.
func (c *Client) Delete(
	ctx context.Context,
	endpoint string,
	query, headers map[string]string,
) ([]byte, int, error) {
	return c.request(ctx, http.MethodDelete, endpoint, nil, query, headers)
}
