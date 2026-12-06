package messaging

import (
	"fmt"

	"github.com/IBM/sarama"
)

// KafkaConfig is where Kafka is and how to connect to it, which every
// connection of the app shares.
type KafkaConfig struct {
	Address  string // Kafka broker host or IP
	Port     int    // Kafka broker port
	Username string // empty for a broker that asks for no login
	Password string
	SSL      bool // encrypts the connection; without it the password can be read on the way
}

func (c KafkaConfig) brokers() []string {
	return []string{fmt.Sprintf("%s:%d", c.Address, c.Port)}
}

// newConfig returns Sarama's settings for a connection, to add the settings of
// its use to.
func (c KafkaConfig) newConfig() *sarama.Config {
	cfg := sarama.NewConfig()
	cfg.Version = sarama.V3_9_0_0 // must match the broker version

	cfg.Net.SASL.Enable = c.Username != ""
	cfg.Net.SASL.Mechanism = sarama.SASLTypePlaintext
	cfg.Net.SASL.User = c.Username
	cfg.Net.SASL.Password = c.Password
	cfg.Net.TLS.Enable = c.SSL

	return cfg
}
