package driving

import (
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/auth"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/deadletters"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameadmin"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameevents"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/health"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/monitoring"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/ratelimit"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/tracing"
)

// Container holds the use cases driving adapters are allowed to call.
type Container struct {
	Health      *health.UseCase
	Monitoring  *monitoring.UseCase
	Auth        *auth.UseCase
	GameAdmin   *gameadmin.UseCase
	GameEvents  *gameevents.UseCase
	RateLimit   *ratelimit.UseCase
	Tracing     *tracing.UseCase
	DeadLetters *deadletters.UseCase
}
