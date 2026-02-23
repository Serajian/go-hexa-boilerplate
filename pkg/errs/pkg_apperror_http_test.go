package errs_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	"boilerplate/pkg/errs"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

func TestHTTPStatus(t *testing.T) {
	validationErr := validator.ValidationErrors{}
	unmarshalErr := &json.UnmarshalTypeError{}

	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{"NilError", nil, http.StatusOK},
		{"DuplicateEntry", errs.ErrDuplicateEntry, http.StatusConflict},
		{"NotFound", errs.ErrNotFound, http.StatusNotFound},
		{"InvalidInput", errs.ErrInvalidInput, http.StatusBadRequest},
		{"Unauthorized", errs.ErrUnauthorized, http.StatusUnauthorized},
		{"Forbidden", errs.ErrForbidden, http.StatusForbidden},
		{"TooMany", errs.ErrTooMany, http.StatusTooManyRequests},
		{"Unavailable", errs.ErrUnavailable, http.StatusServiceUnavailable},
		{"TimeoutError", errs.ErrTimeout, http.StatusGatewayTimeout},
		{"ContextCanceled", context.Canceled, http.StatusGatewayTimeout},
		{"DeadlineExceeded", context.DeadlineExceeded, http.StatusGatewayTimeout},
		{"Internal", errs.ErrInternal, http.StatusInternalServerError},
		{
			"EOFError",
			io.EOF,
			http.StatusBadRequest,
		}, // invalid input
		{
			"ValidationError",
			validationErr,
			http.StatusBadRequest,
		}, // invalid input
		{
			"UnmarshalTypeError",
			unmarshalErr,
			http.StatusBadRequest,
		}, // invalid input
		{"UnknownError", errors.New("random error"), http.StatusInternalServerError}, // fallback
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := errs.HTTPStatus(tt.err)
			assert.Equal(t, tt.expected, status)
		})
	}
}
