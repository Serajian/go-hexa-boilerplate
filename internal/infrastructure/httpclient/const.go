package httpclient

import "time"

const (
	// requestTimeout caps a whole request, body read included, when the caller's
	// context sets no shorter deadline.
	requestTimeout = 30 * time.Second

	dialTimeout           = 5 * time.Second
	keepAlive             = 30 * time.Second
	tlsHandshakeTimeout   = 5 * time.Second
	responseHeaderTimeout = 10 * time.Second
	expectContinueTimeout = 1 * time.Second
	idleConnTimeout       = 90 * time.Second
	maxIdleConns          = 100
	maxIdleConnsPerHost   = 10

	// maxBodyBytes is the largest response body read; a larger one is an error.
	maxBodyBytes = 10 << 20

	// bodySnippet is how much of a body a decode error shows.
	bodySnippet = 512
)
