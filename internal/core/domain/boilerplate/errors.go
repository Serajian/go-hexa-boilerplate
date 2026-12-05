package boilerplate

import "github.com/Serajian/go-hexa-boilerplate/internal/errs"

var (
	ErrNoClientIP  = errs.Invalid("app.no_client_ip", "client ip not found")
	ErrRateLimited = errs.TooManyRequests("app.rate_limited", "rate limit exceeded")
)
