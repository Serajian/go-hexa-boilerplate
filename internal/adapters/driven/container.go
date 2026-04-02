package driven

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/hc"
)

type Container struct {
	HcMessaging   hc.Driven
	HcRepo        hc.Driven
	GameRepo      game.DrivenRepository
	GamePublisher game.DrivenPublisher
}
