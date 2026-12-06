package http

import "github.com/Serajian/go-hexa-boilerplate/internal/errs"

// Errors of a request no route takes.
var (
	errRouteNotFound    = errs.NotFound("request.route_not_found", "no such URL")
	errMethodNotAllowed = errs.MethodNotAllowed(
		"request.method_not_allowed", "this URL does not take this method",
	)
)
