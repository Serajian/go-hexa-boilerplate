package system

import "github.com/Serajian/go-hexa-boilerplate/internal/errs"

var errUnhealthy = errs.Unavailable("app.unhealthy", "service is not ready")
