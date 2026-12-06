// Package ratelimit holds the use case that admits or rejects a client's request.
package ratelimit

import "context"

// admitter is what this use case needs from the app domain.
type admitter interface {
	Admit(ctx context.Context, clientIP string) error
}

type UseCase struct {
	app admitter
}

func New(app admitter) *UseCase {
	return &UseCase{app: app}
}

// Admit returns nil when the request may pass, or an errs error saying why not.
func (u *UseCase) Admit(ctx context.Context, clientIP string) error {
	return u.app.Admit(ctx, clientIP)
}
