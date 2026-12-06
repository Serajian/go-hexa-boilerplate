// Package deadletters holds the use case that gives the messages the app failed
// to handle another chance.
package deadletters

import "context"

// replayer is what this use case needs from the app domain.
type replayer interface {
	ReplayDeadLetters(ctx context.Context) error
}

type UseCase struct {
	app replayer
}

func New(app replayer) *UseCase {
	return &UseCase{app: app}
}

// Replay hands the app again the messages it failed to handle.
func (u *UseCase) Replay(ctx context.Context) error {
	return u.app.ReplayDeadLetters(ctx)
}
