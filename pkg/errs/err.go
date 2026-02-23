package errs

import (
	"errors"
	"net/http"
)

type AppError struct {
	typ        Type
	message    string
	statusCode int
	reason     error
}

func New(t Type, msg string, code int) *AppError {
	return &AppError{typ: t, message: msg, statusCode: code}
}

// WithErr immutable-style
func (e *AppError) WithErr(err error) *AppError {
	cp := *e
	cp.reason = err
	return &cp
}

func (e *AppError) Error() string {
	prefix := e.typ.String() + ": " + e.message
	if e.reason != nil {
		return prefix + " (" + e.reason.Error() + ")"
	}
	return prefix
}

func (e *AppError) Unwrap() error { return e.reason }

func (e *AppError) Type() Type      { return e.typ }
func (e *AppError) Message() string { return e.message }
func (e *AppError) StatusCode() int { return e.statusCode }

// Public user-facing safe payload
type Public struct {
	Type    Type   `json:"type"`
	Message string `json:"message"`
}

func (e *AppError) Public() Public {
	return Public{Type: e.typ, Message: e.message}
}

// helpers

func InternalErr(
	msg string,
) *AppError {
	return New(ErrInternal, msg, http.StatusInternalServerError)
}

func UnauthorizedErr(
	msg string,
) *AppError {
	return New(ErrUnauthorized, msg, http.StatusUnauthorized)
}

func BadRequestErr(
	msg string,
) *AppError {
	return New(ErrInvalidInput, msg, http.StatusBadRequest)
}
func NotFoundErr(msg string) *AppError  { return New(ErrNotFound, msg, http.StatusNotFound) }
func ForbiddenErr(msg string) *AppError { return New(ErrForbidden, msg, http.StatusForbidden) }

func TooManyErr(
	msg string,
) *AppError {
	return New(ErrTooMany, msg, http.StatusTooManyRequests)
}

func UnavailableErr(msg string) *AppError {
	return New(ErrUnavailable, msg, http.StatusServiceUnavailable)
}
func TimeoutErr(msg string) *AppError   { return New(ErrTimeout, msg, http.StatusGatewayTimeout) }
func DuplicateErr(msg string) *AppError { return New(ErrDuplicateEntry, msg, http.StatusConflict) }

// As type guard
func As(err error) (*AppError, bool) {
	var ae *AppError
	ok := errors.As(err, &ae)
	return ae, ok
}
