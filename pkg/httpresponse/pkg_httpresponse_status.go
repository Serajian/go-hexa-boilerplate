package httpresponse

import (
	"boilerplate/pkg/errs"
	"net/http"
)

// HTTPStatus maps app errors to HTTP status codes
func HTTPStatus(err error) int {
	if ae, ok := errs.As(err); ok {
		return ae.StatusCode()
	}

	return http.StatusInternalServerError
}
