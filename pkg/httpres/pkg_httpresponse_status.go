package httpres

import (
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
)

// httpStatus maps app errors to HTTP status codes
func httpStatus(err error) int {
	if ae, ok := errs.As(err); ok {
		return ae.StatusCode()
	}

	return http.StatusInternalServerError
}
