package config

// MQConfig holds configuration settings for the message queue.
type MQConfig struct {
	name     string
	typ      string
	port     int
	address  string
	groupID  string
	username string
	password string
	ssl      bool
}

func (c *MQConfig) Name() string     { return c.name }
func (c *MQConfig) Type() string     { return c.typ }
func (c *MQConfig) Port() int        { return c.port }
func (c *MQConfig) Address() string  { return c.address }
func (c *MQConfig) GroupID() string  { return c.groupID }
func (c *MQConfig) Username() string { return c.username }
func (c *MQConfig) Password() string { return c.password }
func (c *MQConfig) SSL() bool        { return c.ssl }

func initMQConfig(e *env) []MQConfig {
	return []MQConfig{
		getMQ1Config(e),
		getMQ2Config(e),
	}
}

func getMQ1Config(e *env) MQConfig {
	username, password := mqLogin(e, envMQ1Username, envMQ1Password)
	return MQConfig{
		name:     e.required(envMQ1Name, "kafka-producer"),
		typ:      e.oneOf(envMQ1Type, "producer", "producer", "consumer"),
		port:     e.port(envMQ1Port),
		address:  e.required(envMQ1Address, ""),
		groupID:  e.str(envMQ1GroupID, ""),
		username: username,
		password: password,
		ssl:      e.bool(envMQ1SSL),
	}
}

func getMQ2Config(e *env) MQConfig {
	username, password := mqLogin(e, envMQ2Username, envMQ2Password)
	return MQConfig{
		name:     e.required(envMQ2Name, "kafka-consumer"),
		typ:      e.oneOf(envMQ2Type, "consumer", "producer", "consumer"),
		port:     e.port(envMQ2Port),
		address:  e.required(envMQ2Address, ""),
		groupID:  e.required(envMQ2GroupID, ""),
		username: username,
		password: password,
		ssl:      e.bool(envMQ2SSL),
	}
}

// mqLogin reads a username and its password. Both are empty for a queue that
// asks for no login; one without the other is an error.
func mqLogin(e *env, usernameKey, passwordKey string) (username, password string) {
	username, password = e.str(usernameKey, ""), e.str(passwordKey, "")
	if username == "" && password != "" {
		e.fail(usernameKey, "must not be empty when "+passwordKey+" is set")
	}
	if password == "" && username != "" {
		e.fail(passwordKey, "must not be empty when "+usernameKey+" is set")
	}
	return username, password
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
