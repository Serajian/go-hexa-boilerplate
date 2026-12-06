// Package errs is the single error type of everything under internal/.
//
// An *Error carries four things:
//   - Kind:    the category (not found, invalid, …); it decides the status code.
//   - Code:    a stable machine-readable code clients may branch on, part of the
//     API contract ("game.not_found"); defaults to the kind's name.
//   - Message: a short sentence safe to show to a client.
//   - Cause:   the underlying error and the stack where it was wrapped. It is for
//     logs only and is never sent to a client.
//
// Domains declare sentinels once and wrap causes onto them:
//
//	var ErrNotFound = errs.NotFound("game.not_found", "game not found")
//	return ErrNotFound.Wrap(err)
//
// errors.Is(err, ErrNotFound) stays true after Wrap and after any fmt.Errorf
// %w wrapping on the way up.
package errs

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
)

// Code is a stable, machine-readable error code shared with clients. Domain
// codes are prefixed with the domain name: "game.not_found".
type Code string

type Error struct {
	kind    Kind
	code    Code
	message string
	cause   error
	root    *Error    // the sentinel this error was wrapped from; nil for a sentinel
	stack   []uintptr // where Wrap was called; nil for a sentinel
}

// New builds an error; code may be empty, then Code() reports the kind's name.
func New(kind Kind, code Code, message string) *Error {
	return &Error{kind: kind, code: code, message: message}
}

func Internal(code Code, message string) *Error { return New(KindInternal, code, message) }

func Invalid(code Code, message string) *Error { return New(KindInvalid, code, message) }

func Unauthorized(code Code, message string) *Error { return New(KindUnauthorized, code, message) }

func Forbidden(code Code, message string) *Error { return New(KindForbidden, code, message) }

func NotFound(code Code, message string) *Error { return New(KindNotFound, code, message) }

func Conflict(code Code, message string) *Error { return New(KindConflict, code, message) }

func TooManyRequests(code Code, message string) *Error {
	return New(KindTooManyRequests, code, message)
}

func Unavailable(code Code, message string) *Error { return New(KindUnavailable, code, message) }

func Timeout(code Code, message string) *Error { return New(KindTimeout, code, message) }

func MethodNotAllowed(code Code, message string) *Error {
	return New(KindMethodNotAllowed, code, message)
}

// Wrap returns a copy of e with cause attached and the caller's stack recorded.
// The copy still matches e with errors.Is. e itself is not modified, so
// sentinels are safe to wrap concurrently. Wrap(nil) returns e.
func (e *Error) Wrap(cause error) *Error {
	if cause == nil {
		return e
	}
	cp := *e
	cp.root = e.identity()
	if e.cause != nil {
		cp.cause = fmt.Errorf("%w: %w", e.cause, cause)
	} else {
		cp.cause = cause
	}
	cp.stack = callers()
	return &cp
}

// WithMessage returns a copy of e with another message, for what only the
// moment knows: which field is missing. The copy still matches e with errors.Is.
func (e *Error) WithMessage(message string) *Error {
	cp := *e
	cp.root = e.identity()
	cp.message = message
	return &cp
}

func (e *Error) Kind() Kind { return e.kind }

// Code is the explicit code, or the kind's name when none was given.
func (e *Error) Code() Code {
	if e.code == "" {
		return Code(e.kind.String())
	}
	return e.code
}

func (e *Error) Message() string { return e.message }

// Cause is the underlying error, for logs only.
func (e *Error) Cause() error { return e.cause }

// Error is the full text for logs: code, message and cause.
func (e *Error) Error() string {
	s := string(e.Code()) + ": " + e.message
	if e.cause != nil {
		s += ": " + e.cause.Error()
	}
	return s
}

func (e *Error) Unwrap() error { return e.cause }

// Is reports whether target is the sentinel e was created or wrapped from.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.identity() == e.identity()
}

// StackTrace lists the frames where Wrap was called, one per line; empty for an
// error that was never wrapped.
func (e *Error) StackTrace() string {
	if len(e.stack) == 0 {
		return ""
	}
	var b strings.Builder
	frames := runtime.CallersFrames(e.stack)
	for {
		f, more := frames.Next()
		fmt.Fprintf(&b, "%s\n\t%s:%d\n", f.Function, f.File, f.Line)
		if !more {
			break
		}
	}
	return b.String()
}

func (e *Error) identity() *Error {
	if e.root != nil {
		return e.root
	}
	return e
}

func callers() []uintptr {
	pc := make([]uintptr, 32)
	n := runtime.Callers(3, pc) // skip runtime.Callers, callers, Wrap
	return pc[:n]
}

// As finds the first *Error in err's chain.
func As(err error) (*Error, bool) {
	var e *Error
	ok := errors.As(err, &e)
	return e, ok
}

// KindOf is the kind of the first *Error in err's chain; any other error,
// including nil, is KindInternal.
func KindOf(err error) Kind {
	if e, ok := As(err); ok {
		return e.kind
	}
	return KindInternal
}
