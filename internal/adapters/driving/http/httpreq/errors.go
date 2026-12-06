package httpreq

import "github.com/Serajian/go-hexa-boilerplate/internal/errs"

// Errors of the HTTP layer itself: the request never reached a use case.
var (
	errInvalidBody  = errs.Invalid("request.invalid_body", "invalid request body")
	errInvalidID    = errs.Invalid("request.invalid_id", "id must be an integer")
	errInvalidQuery = errs.Invalid("request.invalid_query", "page and size must be integers")
)
