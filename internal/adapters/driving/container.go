package driving

import (
	"boilerplate/internal/core/domain/game"
	"boilerplate/internal/core/domain/hc"
)

type Container struct {
	HealthCheckSRV hc.Driving
	GameSRV        game.Driving
}
