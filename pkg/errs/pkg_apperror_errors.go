package errs

import (
	"errors"
	"fmt"
)

type AppErr error

// Core application/domain errors
var (
	ErrEmpty          AppErr = errors.New("EMPTY")
	ErrDuplicateEntry AppErr = errors.New("DUPLICATE_ENTRY")
	ErrNotFound       AppErr = errors.New("NOT_FOUND")
	ErrInvalidInput   AppErr = errors.New("INVALID_INPUT")
	ErrUnauthorized   AppErr = errors.New("UNAUTHORIZED")
	ErrForbidden      AppErr = errors.New("FORBIDDEN")
	ErrTooMany        AppErr = errors.New("TOO_MANY_REQUESTS")
	ErrUnavailable    AppErr = errors.New("SERVICE_UNAVAILABLE")
	ErrTimeout        AppErr = errors.New("TIMEOUT")
	ErrInternal       AppErr = errors.New("INTERNAL_ERROR")
)

func NewAppErr(err AppErr) error {
	return err
}

func NewErrEmpty(msg string) error {
	return fmt.Errorf("%w: %s", ErrEmpty, msg)
}

func NewErrDuplicateEntry(msg string) error {
	return fmt.Errorf("%w: %s", ErrDuplicateEntry, msg)
}

func NewErrNotFound(msg string) error {
	return fmt.Errorf("%w: %s", ErrNotFound, msg)
}

func NewErrInvalidInput(msg string) error {
	return fmt.Errorf("%w: %s", ErrInvalidInput, msg)
}

func NewErrUnauthorized(msg string) error {
	return fmt.Errorf("%w: %s", ErrUnauthorized, msg)
}

func NewErrForbidden(msg string) error {
	return fmt.Errorf("%w: %s", ErrForbidden, msg)
}

func NewErrTooMany(msg string) error {
	return fmt.Errorf("%w: %s", ErrTooMany, msg)
}

func NewErrUnavailable(msg string) error {
	return fmt.Errorf("%w: %s", ErrUnavailable, msg)
}

func NewErrTimeout(msg string) error {
	return fmt.Errorf("%w: %s", ErrTimeout, msg)
}

func NewErrInternal(msg string) error {
	return fmt.Errorf("%w: %s", ErrInternal, msg)
}
