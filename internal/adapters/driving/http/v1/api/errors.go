package api

import "github.com/Serajian/go-hexa-boilerplate/internal/errs"

// Errors of the HTTP layer itself: the request never reached a use case.
var (
	errInvalidBody = errs.Invalid("request.invalid_body", "invalid request body")
	errMissingID   = errs.Invalid("request.missing_id", "id is required")
	errInvalidID   = errs.Invalid("request.invalid_id", "id must be an integer")
)
