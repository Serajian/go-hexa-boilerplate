// Package health holds the use case that reports whether the app can serve.
package health

import "context"

// checker is what this use case needs from the app domain.
type checker interface {
	HC(ctx context.Context) (bool, map[string]string)
	Started(ctx context.Context) bool
	Ready(ctx context.Context) (bool, map[string]string)
	Drain()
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

// Started reports whether the app has finished starting (a startup probe).
func (u *UseCase) Started(ctx context.Context) bool {
	return u.app.Started(ctx)
}

// Ready reports whether the app should be sent work now (a readiness probe),
// and each dependency's status.
func (u *UseCase) Ready(ctx context.Context) (bool, map[string]string) {
	return u.app.Ready(ctx)
}

// Drain takes the app out of service at the start of the shutdown.
func (u *UseCase) Drain() {
	u.app.Drain()
}
