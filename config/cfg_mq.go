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
