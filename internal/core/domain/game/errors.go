package game

import "github.com/Serajian/go-hexa-boilerplate/internal/errs"

var (
	ErrNotFound      = errs.NotFound("game.not_found", "game not found")
	ErrDuplicate     = errs.Conflict("game.duplicate", "game already exists")
	ErrInvalidStatus = errs.Invalid("game.invalid_status", "invalid game status")
	ErrInvalidCursor = errs.Invalid("game.invalid_cursor", "invalid page cursor")
	ErrInternal      = errs.Internal("game.internal", "game internal error")
)
