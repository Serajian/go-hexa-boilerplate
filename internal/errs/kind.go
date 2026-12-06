package errs

// Kind is the category of an error. It decides the status a transport answers
// with; it says nothing about which domain the error came from.
type Kind uint8

const (
	// KindInternal is the zero value: an error nobody classified is treated as
	// internal, never as the caller's fault.
	KindInternal Kind = iota
	KindInvalid
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindTooManyRequests
	KindUnavailable
	KindTimeout
	KindMethodNotAllowed
)

func (k Kind) String() string {
	switch k {
	case KindInvalid:
		return "invalid"
	case KindUnauthorized:
		return "unauthorized"
	case KindForbidden:
		return "forbidden"
	case KindNotFound:
		return "not_found"
	case KindConflict:
		return "conflict"
	case KindTooManyRequests:
		return "too_many_requests"
	case KindUnavailable:
		return "unavailable"
	case KindTimeout:
		return "timeout"
	case KindMethodNotAllowed:
		return "method_not_allowed"
	default:
		return "internal"
	}
}
