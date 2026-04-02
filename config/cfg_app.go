package config

type AppConfig struct {
	Name          string
	IsMaster      bool
	Debug         bool
	LogLevel      string
	LogCallerSkip int
	Port          int
	SecretSalt    string
	AdminToken    string
}

func initAppCFG() *AppConfig {
	return &AppConfig{
		Name:          getEnv(envAppName, "Mohsen"),
		IsMaster:      getEnvAsBool(envAppIsMaster, false),
		Debug:         getEnvAsBool(envAppDebug, false),
		LogLevel:      getEnv(envAppLogLevel, "trace"),
		LogCallerSkip: getEnvAsInt(envAppLogCallerSkip, 3),
		Port:          getEnvAsInt(envAppPort, 2020),
		SecretSalt:    getEnv(envAppSecretSalt, ""),
	}
}
