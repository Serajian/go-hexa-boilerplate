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

	instance = &Config{
		App: &AppConfig{
			Name:          getEnv(identifiers.AppNameKey, "InfraFund"),
			IsMaster:      getEnvAsBool(identifiers.AppIsMasterKey, false),
			Debug:         getEnvAsBool(identifiers.AppDebugKey, false),
			LogLevel:      getEnv(identifiers.AppLogLevelKey, "trace"),
			LogCallerSkip: getEnvAsInt(identifiers.AppLogCallerSkip, 3),
			Port:          getEnvAsInt(identifiers.AppPortKey, 2020),
			SecretSalt:    getEnv(identifiers.AppSecretSaltKey, ""),
		},

		Databases: []DatabaseConfig{
			{
				Type:     getEnv("DATABASE_1_TYPE", "postgres"),
				Host:     getEnv("DATABASE_1_HOST", "127.0.0.1"),
				Name:     getEnv("DATABASE_1_NAME", "postgres"),
				Port:     getEnvAsInt("DATABASE_1_PORT", 5432),
				User:     getEnv("DATABASE_1_USER", "postgres"),
				Password: getEnv("DATABASE_1_PASSWORD", ""),
				SSL:      getEnvAsBool("DATABASE_1_SSL", false),
			},
			{
				Type:     getEnv("DATABASE_2_TYPE", "redis"),
				Host:     getEnv("DATABASE_2_HOST", "127.0.0.1"),
				Port:     getEnvAsInt("DATABASE_2_PORT", 6379),
				Password: getEnv("DATABASE_2_PASSWORD", ""),
			},
		},
		HTTPServer: &HTTPServerConfig{
			Timeout: Timeout{
				Write:    getEnvAsInt(identifiers.HttpServerTimeoutWriteKey, 10),
				Read:     getEnvAsInt(identifiers.HttpServerTimeoutReadKey, 10),
				Idle:     getEnvAsInt(identifiers.HttpServerTimeoutIdleKey, 10),
				Shutdown: getEnvAsInt(identifiers.HttpServerTimeoutShutdownKey, 10),
			},
		},
		MQ: []MQConfig{
			{
				Name:     getEnv("MQ_1_NAME", ""),
				Type:     getEnv("MQ_1_TYPE", ""),
				Port:     getEnvAsInt("MQ_1_PORT", 0),
				Address:  getEnv("MQ_1_ADDRESS", ""),
				GroupID:  getEnv("MQ_1_GROUP_ID", ""),
				Topics:   nil,
				Username: getEnv("MQ_1_USERNAME", ""),
				Password: getEnv("MQ_1_PASSWORD", ""),
			},
			{
				Name:    getEnv("MQ_2_NAME", ""),
				Type:    getEnv("MQ_2_TYPE", ""),
				Port:    getEnvAsInt("MQ_2_PORT", 0),
				Address: getEnv("MQ_2_ADDRESS", ""),
				GroupID: getEnv("MQ_2_GROUP_ID", ""),
				Topics: []string{
					"hc_kharazmi",
					"kharazmi",
				},
				Username: getEnv("MQ_2_USERNAME", ""),
				Password: getEnv("MQ_2_PASSWORD", ""),
			},
		},
	}
}

func Get() Config {
	return *instance
}

var instance *Config

// Config holds the configuration values
type Config struct {
	App        *AppConfig        `mapstructure:"app"`
	HTTPServer *HTTPServerConfig `mapstructure:"http_server"`
	Databases  []DatabaseConfig  `mapstructure:"databases"`
	MQ         []MQConfig        `mapstructure:"mq"`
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
