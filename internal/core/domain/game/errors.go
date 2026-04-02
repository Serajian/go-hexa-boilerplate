package game

import (
	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
)

var (
	ErrNotFound  = errs.NotFoundErr("game not found")
	ErrInternal  = errs.InternalErr("game internal error")
	ErrDuplicate = errs.DuplicateErr("game already exists")
)
