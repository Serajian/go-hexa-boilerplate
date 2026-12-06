package user

import "github.com/Serajian/go-hexa-boilerplate/internal/errs"

var (
	ErrNotFound  = errs.NotFound("user.not_found", "user not found")
	ErrDuplicate = errs.Conflict("user.duplicate", "username is taken")
	// ErrWrongCredentials does not say which of the two is wrong.
	ErrWrongCredentials = errs.Unauthorized("user.wrong_credentials",
		"wrong username or password")
	ErrInvalidUsername = errs.Invalid("user.invalid_username", "username is required")
	ErrInvalidPassword = errs.Invalid("user.invalid_password",
		"password needs at least 8 characters, and at most 72 bytes")
	ErrInternal = errs.Internal("user.internal", "user internal error")
)
