package driven

import "boilerplate/internal/ports"

type Driven struct {
	PostgresHC   ports.HealthChecker
	RedisHC      ports.HealthChecker
	PostgresGame ports.GameRepository
}
