package driven

import (
	"boilerplate/internal/core/domain/game"
	"boilerplate/internal/core/domain/hc"
)

type Container struct {
	HcMessaging   hc.Driven
	HcRepo        hc.Driven
	GameRepo      game.Repository
	GamePublisher game.Publisher
}
