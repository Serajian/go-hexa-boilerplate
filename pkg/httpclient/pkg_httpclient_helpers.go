package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// ---------- Helpers ----------

// sendJSON marshals body into JSON and sends the request.
func (c *Client) sendJSON(
	ctx context.Context,
	method, endpoint string,
	body interface{},
	query, headers map[string]string,
) ([]byte, int, error) {
	if body == nil {
		return c.request(ctx, method, endpoint, nil, query, headers)
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, 0, err
	}
	if headers == nil {
		headers = make(map[string]string)
	}
	headers["Content-Type"] = "application/json"
	return c.request(ctx, method, endpoint, jsonBody, query, headers)
}

// request executes an HTTP request with retries.
func (c *Client) request(
	ctx context.Context,
	method, endpoint string,
	body []byte,
	query, headers map[string]string,
) ([]byte, int, error) {
	fullURL, err := c.buildURL(endpoint, query)
	if err != nil {
		return nil, 0, err
	}

	var resp *http.Response
	for i := 0; i <= c.retries; i++ {
		var req *http.Request

		if body != nil {
			// use a new reader each retry
			reader := bytes.NewReader(body)
			req, err = http.NewRequestWithContext(ctx, method, fullURL, io.NopCloser(reader))
		} else {
			req, err = http.NewRequestWithContext(ctx, method, fullURL, nil)
		}
		if err != nil {
			return nil, 0, err
		}

		// default headers
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}
		// request-specific headers (override defaults)
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err = c.httpClient.Do(req)
		if err == nil {
			if resp.StatusCode >= 500 && i < c.retries {
				_ = resp.Body.Close()
				time.Sleep(c.backoff)
				continue
			}
			break
		}
		if i < c.retries {
			time.Sleep(c.backoff)
		}
	}
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	return respBody, resp.StatusCode, nil
}

// ---------- JSON Decoder ----------

// HTTPError represents a structured HTTP error response.
type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("httpserver error: status=%d body=%s", e.Status, e.Body)
}

// DecodeJSON executes a request and decodes JSON into type T.
func DecodeJSON[T any](
	ctx context.Context,
	client *Client,
	method, endpoint string,
	query map[string]string,
	body interface{},
	headers map[string]string,
) (int, T, error) {
	var zero T

	// marshal request body if exists
	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			return 0, zero, err
		}
		if headers == nil {
			headers = make(map[string]string)
		}
		headers["Content-Type"] = "application/json"
	}

	// send request
	respBody, status, err := client.request(ctx, method, endpoint, reqBody, query, headers)
	if err != nil {
		return status, zero, err
	}

	// handle error status codes
	if status >= http.StatusBadRequest {
		return status, zero, &HTTPError{Status: status, Body: string(respBody)}
	}

	// decode response
	var target T
	if err = json.Unmarshal(respBody, &target); err != nil {
		return status, zero, err
	}

	return status, target, nil
}

// ---------- URL Builder ----------

// buildURL attaches query params to baseURL+endpoint safely.
func (c *Client) buildURL(endpoint string, query map[string]string) (string, error) {
	u, err := url.Parse(c.baseURL + endpoint)
	if err != nil {
		return "", err
	}
	if query != nil {
		q := u.Query()
		for k, v := range query {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
	}
	return u.String(), nil
}
