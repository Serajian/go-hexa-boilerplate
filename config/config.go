package config

import (
	"log"
	"os"
	"strconv"

	"boilerplate/identifiers"
	"boilerplate/pkg/logger"

	"github.com/joho/godotenv"
)

func init() {
	if os.Getenv(identifiers.StageKey) == identifiers.LocalStageKey {
		if err := godotenv.Load(); err != nil {
			log.Panic("Error loading .env file")
		}
		log.Println(".env file loaded")
	}

	instance = &Config{}
	instance.App = getAppCFG()
	instance.HTTPServer = getHTTPServerCFG()
	instance.Databases = getDatabasesCFG()
	instance.MQ = getMessageQueueCFG()
}

func Get() *Config {
	return instance
}

var instance *Config

// Config holds the configuration values
type Config struct {
	App        *AppConfig
	HTTPServer *HTTPServerConfig
	Databases  []DatabaseConfig
	MQ         []MQConfig
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		logger.Error(
			"error converting value to int",
			"key",
			key,
			"value_str",
			valueStr,
			"default_value",
			defaultValue,
		)
		return defaultValue
	}
	return value
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		logger.Error(
			"error converting value to bool",
			"key",
			key,
			"value_str",
			valueStr,
			"default_value",
			defaultValue,
		)
		return defaultValue
	}
	return value
}

func getAppCFG() *AppConfig {
	return &AppConfig{
		name:          getEnv(identifiers.AppNameKey, "InfraFund"),
		isMaster:      getEnvAsBool(identifiers.AppIsMasterKey, false),
		debug:         getEnvAsBool(identifiers.AppDebugKey, false),
		logLevel:      getEnv(identifiers.AppLogLevelKey, "trace"),
		logCallerSkip: getEnvAsInt(identifiers.AppLogCallerSkip, 3),
		port:          getEnvAsInt(identifiers.AppPortKey, 2020),
		secretSalt:    getEnv(identifiers.AppSecretSaltKey, ""),
	}
}

func getHTTPServerCFG() *HTTPServerConfig {
	return &HTTPServerConfig{
		timeout: timeout{
			write:    getEnvAsInt(identifiers.HttpServerTimeoutWriteKey, 10),
			read:     getEnvAsInt(identifiers.HttpServerTimeoutReadKey, 10),
			idle:     getEnvAsInt(identifiers.HttpServerTimeoutIdleKey, 10),
			shutdown: getEnvAsInt(identifiers.HttpServerTimeoutShutdownKey, 10),
		},
	}
}

func getMessageQueueCFG() []MQConfig {
	return []MQConfig{
		{
			name:     getEnv("MQ_1_NAME", ""),
			typ:      getEnv("MQ_1_TYPE", ""),
			port:     getEnvAsInt("MQ_1_PORT", 0),
			address:  getEnv("MQ_1_ADDRESS", ""),
			groupID:  getEnv("MQ_1_GROUP_ID", ""),
			topics:   nil,
			username: getEnv("MQ_1_USERNAME", ""),
			password: getEnv("MQ_1_PASSWORD", ""),
		},
		{
			name:    getEnv("MQ_2_NAME", ""),
			typ:     getEnv("MQ_2_TYPE", ""),
			port:    getEnvAsInt("MQ_2_PORT", 0),
			address: getEnv("MQ_2_ADDRESS", ""),
			groupID: getEnv("MQ_2_GROUP_ID", ""),
			topics: []string{
				"hc_kharazmi",
				"kharazmi",
			},
			username: getEnv("MQ_2_USERNAME", ""),
			password: getEnv("MQ_2_PASSWORD", ""),
		},
	}
}

func getDatabasesCFG() []DatabaseConfig {
	return []DatabaseConfig{
		{
			typ:      getEnv("DATABASE_1_TYPE", "postgres"),
			host:     getEnv("DATABASE_1_HOST", "127.0.0.1"),
			name:     getEnv("DATABASE_1_NAME", "postgres"),
			port:     getEnvAsInt("DATABASE_1_PORT", 5432),
			user:     getEnv("DATABASE_1_USER", "postgres"),
			password: getEnv("DATABASE_1_PASSWORD", ""),
			ssl:      getEnvAsBool("DATABASE_1_SSL", false),
		},
		{
			typ:      getEnv("DATABASE_2_TYPE", "redis"),
			host:     getEnv("DATABASE_2_HOST", "127.0.0.1"),
			port:     getEnvAsInt("DATABASE_2_PORT", 6379),
			password: getEnv("DATABASE_2_PASSWORD", ""),
		},
	}
}
