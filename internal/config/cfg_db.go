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

func initDatabasesConfig(e *env) []DatabaseConfig {
	return []DatabaseConfig{
		getDB1Config(e),
		getDB2Config(e),
	}
}

func getDB1Config(e *env) DatabaseConfig {
	return DatabaseConfig{
		Typ:      e.str(envDB1Type, "postgres"),
		Host:     e.str(envDB1Host, "127.0.0.1"),
		Name:     e.str(envDB1Name, "postgres"),
		Port:     e.int(envDB1Port, 5432),
		User:     e.str(envDB1User, "postgres"),
		Password: e.str(envDB1Password, ""),
		SSL:      e.bool(envDB1SSL, false),
	}
}

func getDB2Config(e *env) DatabaseConfig {
	return DatabaseConfig{
		Typ:      e.str(envDB2Type, "redis"),
		Host:     e.str(envDB2Host, "127.0.0.1"),
		Port:     e.int(envDB2Port, 6379),
		Password: e.str(envDB2Password, ""),
	}
}
