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

func initDatabasesCFG() []DatabaseConfig {
	return []DatabaseConfig{
		getDB1CFG(),
		getDB2CFG(),
	}
}

func getDB1CFG() DatabaseConfig {
	return DatabaseConfig{
		typ:      getEnv(envDB1Type, "postgres"),
		host:     getEnv(envDB1Host, "127.0.0.1"),
		name:     getEnv(envDB1Name, "postgres"),
		port:     getEnvAsInt(envDB1Port, 5432),
		user:     getEnv(envDB1User, "postgres"),
		password: getEnv(envDB1Password, ""),
		ssl:      getEnvAsBool(envDB1SSL, false),
	}
}

func getDB2CFG() DatabaseConfig {
	return DatabaseConfig{
		typ:      getEnv(envDB2Type, "redis"),
		host:     getEnv(envDB2Host, "127.0.0.1"),
		port:     getEnvAsInt(envDB2Port, 6379),
		password: getEnv(envDB2Password, ""),
	}
}
