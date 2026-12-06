package game

import "github.com/Serajian/go-hexa-boilerplate/internal/errs"

var (
	ErrNotFound      = errs.NotFound("game.not_found", "game not found")
	ErrDuplicate     = errs.Conflict("game.duplicate", "game already exists")
	ErrInvalidStatus = errs.Invalid("game.invalid_status", "invalid game status")
	ErrInvalidName   = errs.Invalid("game.invalid_name", "game name is required")
	ErrInvalidDates  = errs.Invalid("game.invalid_dates",
		"game needs a start and an end date, the end not before the start")
	ErrInvalidCursor = errs.Invalid("game.invalid_cursor", "invalid page cursor")
	ErrInternal      = errs.Internal("game.internal", "game internal error")
)
