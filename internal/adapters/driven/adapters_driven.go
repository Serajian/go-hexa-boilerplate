package driven

import "boilerplate/internal/ports"

type Driven struct {
	KafkaProducerHC ports.HealthChecker
	PostgresHC      ports.HealthChecker
	RedisHC         ports.HealthChecker
	Kafka           ports.Producer
	PostgresGame    ports.GameRepository
}
