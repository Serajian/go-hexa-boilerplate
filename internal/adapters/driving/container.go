package driving

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/diagnostics"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

type Container struct {
	DiagnosticsSRV diagnostics.Driving
	GameSRV        game.Driving
}
