package errs

type Type string

// Core application/domain errors
var (
	ErrEmpty          Type = "EMPTY"
	ErrDuplicateEntry Type = "DUPLICATE_ENTRY"
	ErrNotFound       Type = "NOT_FOUND"
	ErrInvalidInput   Type = "INVALID_INPUT"
	ErrUnauthorized   Type = "UNAUTHORIZED"
	ErrForbidden      Type = "FORBIDDEN"
	ErrTooMany        Type = "TOO_MANY_REQUESTS"
	ErrUnavailable    Type = "SERVICE_UNAVAILABLE"
	ErrTimeout        Type = "TIMEOUT"
	ErrInternal       Type = "INTERNAL_ERROR"
)

func (t Type) String() string {
	return string(t)
}
