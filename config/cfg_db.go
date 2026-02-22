package config

type DatabaseConfig struct {
	typ      string
	host     string
	port     int
	user     string
	password string
	name     string
	keySpace string
	ssl      bool
}

func (c *DatabaseConfig) Type() string     { return c.typ }
func (c *DatabaseConfig) Name() string     { return c.name }
func (c *DatabaseConfig) Host() string     { return c.host }
func (c *DatabaseConfig) Port() int        { return c.port }
func (c *DatabaseConfig) User() string     { return c.user }
func (c *DatabaseConfig) Password() string { return c.password }
func (c *DatabaseConfig) KeySpace() string { return c.keySpace }
func (c *DatabaseConfig) SSL() bool        { return c.ssl }
