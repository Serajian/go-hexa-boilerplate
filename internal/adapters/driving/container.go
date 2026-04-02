package driving

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/hc"
)

type Container struct {
	HealthCheckSRV hc.Driving
	GameSRV        game.Driving
}
