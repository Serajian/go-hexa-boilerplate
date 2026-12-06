package config

type DatabaseConfig struct {
	Typ      string
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSL      bool
}

func initDatabasesConfig(e *env) []DatabaseConfig {
	return []DatabaseConfig{
		getDB1Config(e),
		getDB2Config(e),
	}
}

// Where a database is and how to log in to it have no default: a service that
// misses a key must not reach another database, and migrate it.
func getDB1Config(e *env) DatabaseConfig {
	e.required(envDB1Password, "") // only the check: it trims, and a password is kept as it is
	return DatabaseConfig{
		Typ:      e.oneOf(envDB1Type, "postgres", "postgres", "redis"),
		Host:     e.required(envDB1Host, ""),
		Name:     e.required(envDB1Name, ""),
		Port:     e.port(envDB1Port),
		User:     e.required(envDB1User, ""),
		Password: e.str(envDB1Password, ""),
		SSL:      e.bool(envDB1SSL, false),
	}
}

func getDB2Config(e *env) DatabaseConfig {
	return DatabaseConfig{
		Typ:      e.oneOf(envDB2Type, "redis", "postgres", "redis"),
		Host:     e.required(envDB2Host, ""),
		Port:     e.port(envDB2Port),
		Password: e.str(envDB2Password, ""),
	}
}
