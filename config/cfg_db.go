package config

type DatabaseConfig struct {
	Typ      string
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	KeySpace string
	SSL      bool
}

func initDatabasesCFG() []DatabaseConfig {
	return []DatabaseConfig{
		getDB1CFG(),
		getDB2CFG(),
	}
}

func getDB1CFG() DatabaseConfig {
	return DatabaseConfig{
		Typ:      getEnv(envDB1Type, "postgres"),
		Host:     getEnv(envDB1Host, "127.0.0.1"),
		Name:     getEnv(envDB1Name, "postgres"),
		Port:     getEnvAsInt(envDB1Port, 5432),
		User:     getEnv(envDB1User, "postgres"),
		Password: getEnv(envDB1Password, ""),
		SSL:      getEnvAsBool(envDB1SSL, false),
	}
}

func getDB2CFG() DatabaseConfig {
	return DatabaseConfig{
		Typ:      getEnv(envDB2Type, "redis"),
		Host:     getEnv(envDB2Host, "127.0.0.1"),
		Port:     getEnvAsInt(envDB2Port, 6379),
		Password: getEnv(envDB2Password, ""),
	}
}
