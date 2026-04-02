package httpresponse

import (
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
)

// HTTPStatus maps app errors to HTTP status codes
func HTTPStatus(err error) int {
	if ae, ok := errs.As(err); ok {
		return ae.StatusCode()
	}

	return http.StatusInternalServerError
}
