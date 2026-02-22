package config

type AppConfig struct {
	name          string
	isMaster      bool
	debug         bool
	logLevel      string
	logCallerSkip int
	port          int
	secretSalt    string
}

func (c *AppConfig) Name() string       { return c.name }
func (c *AppConfig) IsMaster() bool     { return c.isMaster }
func (c *AppConfig) Debug() bool        { return c.debug }
func (c *AppConfig) LogLevel() string   { return c.logLevel }
func (c *AppConfig) LogCallerSkip() int { return c.logCallerSkip }
func (c *AppConfig) Port() int          { return c.port }
func (c *AppConfig) SecretSalt() string { return c.secretSalt }

func initAppCFG() *AppConfig {
	return &AppConfig{
		name:          getEnv(envAppName, "InfraFund"),
		isMaster:      getEnvAsBool(envAppIsMaster, false),
		debug:         getEnvAsBool(envAppDebug, false),
		logLevel:      getEnv(envAppLogLevel, "trace"),
		logCallerSkip: getEnvAsInt(envAppLogCallerSkip, 3),
		port:          getEnvAsInt(envAppPort, 2020),
		secretSalt:    getEnv(envAppSecretSalt, ""),
	}
}
