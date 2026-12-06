package config

// MQConfig holds configuration settings for the message queue.
type MQConfig struct {
	name     string
	typ      string
	port     int
	address  string
	groupID  string
	topics   []string
	username string
	password string
}

func (c *MQConfig) Name() string     { return c.name }
func (c *MQConfig) Type() string     { return c.typ }
func (c *MQConfig) Port() int        { return c.port }
func (c *MQConfig) Address() string  { return c.address }
func (c *MQConfig) GroupID() string  { return c.groupID }
func (c *MQConfig) Topics() []string { return c.topics }
func (c *MQConfig) Username() string { return c.username }
func (c *MQConfig) Password() string { return c.password }

func initMQConfig(e *env) []MQConfig {
	return []MQConfig{
		getMQ1Config(e),
		getMQ2Config(e),
	}
}

func getMQ1Config(e *env) MQConfig {
	return MQConfig{
		name:     e.str(envMQ1Name, ""),
		typ:      e.str(envMQ1Type, ""),
		port:     e.int(envMQ1Port, 0),
		address:  e.str(envMQ1Address, ""),
		groupID:  e.str(envMQ1GroupID, ""),
		topics:   e.list(envMQ1Topics),
		username: e.str(envMQ1Username, ""),
		password: e.str(envMQ1Password, ""),
	}
}

func getMQ2Config(e *env) MQConfig {
	return MQConfig{
		name:     e.str(envMQ2Name, ""),
		typ:      e.str(envMQ2Type, ""),
		port:     e.int(envMQ2Port, 0),
		address:  e.str(envMQ2Address, ""),
		groupID:  e.str(envMQ2GroupID, ""),
		topics:   e.list(envMQ2Topics),
		username: e.str(envMQ2Username, ""),
		password: e.str(envMQ2Password, ""),
	}
}

// TopicsConfig names each Kafka topic once, grouped by the domain whose events
// it carries, for the publisher that writes it and the consumer that reads it;
// docs/asyncapi.yaml describes its messages.
type TopicsConfig struct {
	Game GameTopicsConfig
}

// GameTopicsConfig has one field per game event. The game publisher's
// GameTopics mirrors it field for field, so bootstrap hands it over whole.
type GameTopicsConfig struct {
	Created string
}

func initTopicsConfig(e *env) TopicsConfig {
	return TopicsConfig{
		Game: GameTopicsConfig{
			Created: e.required(envTopicGameCreated, "game.created"),
		},
	}
}
