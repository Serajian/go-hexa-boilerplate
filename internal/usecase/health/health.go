// Package health holds the use case that reports whether the app can serve.
package health

import "context"

// checker is what this use case needs from the app domain.
type checker interface {
	HC(ctx context.Context) (bool, map[string]string)
}

type UseCase struct {
	app checker
}

func New(app checker) *UseCase {
	return &UseCase{app: app}
}

// Check reports whether every dependency is healthy, and each one's status.
func (u *UseCase) Check(ctx context.Context) (bool, map[string]string) {
	return u.app.HC(ctx)
}
