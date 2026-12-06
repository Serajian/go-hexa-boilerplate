package event

import "github.com/Serajian/go-hexa-boilerplate/internal/errs"

// Errors of the message layer itself: the message never reached a use case.
var errMalformed = errs.Invalid("message.malformed", "message payload is malformed")
