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

func initMessageQueueCFG() []MQConfig {
	return []MQConfig{
		getMQ1CFG(),
		getMQ2CFG(),
	}
}

func getMQ1CFG() MQConfig {
	return MQConfig{
		name:     getEnv(envMQ1Name, ""),
		typ:      getEnv(envMQ1Type, ""),
		port:     getEnvAsInt(envMQ1Port, 0),
		address:  getEnv(envMQ1Address, ""),
		groupID:  getEnv(envMQ1GroupID, ""),
		topics:   nil,
		username: getEnv(envMQ1Username, ""),
		password: getEnv(envMQ1Password, ""),
	}
}

func getMQ2CFG() MQConfig {
	return MQConfig{
		name:    getEnv(envMQ2Name, ""),
		typ:     getEnv(envMQ2Type, ""),
		port:    getEnvAsInt(envMQ2Port, 0),
		address: getEnv(envMQ2Address, ""),
		groupID: getEnv(envMQ2GroupID, ""),
		topics: []string{
			"HC",
			// TODO: change by app name
			"kharazmi",
		},
		username: getEnv(envMQ2Username, ""),
		password: getEnv(envMQ2Password, ""),
	}
}
