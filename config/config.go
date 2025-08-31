package config

import (
	"boilerplate/pkg/logger"

	"github.com/Serajian/go-configmgr/configmgr"
)

var instance *Config

type Config struct {
	AppConfig AppConfig
	DBConfig  []DBConfig
	MQConfig  MQConfig
}

type AppConfig struct {
	Name     string `json:"APP_NAME" validate:"required"`
	Port     int    `json:"APP_PORT" validate:"required"`
	Debug    bool   `json:"APP_DEBUG" default:"true"`
	IsMaster bool   `json:"APP_IS_MASTER" validate:"required"`
}

type DBConfig struct {
	Name     string `json:"DB_NAME" validate:"required"`
	Type     string `json:"DB_TYPE" validate:"required"`
	User     string `json:"DB_USER" validate:"required"`
	Password string `json:"DB_PASSWORD" validate:"required"`
	Host     string `json:"DB_HOST" validate:"required"`
	Port     int    `json:"DB_PORT" validate:"required"`
	SSL      bool   `json:"DB_SSL"`
}

type MQConfig struct {
	Name    string `json:"MQ_NAME" validate:"required"`
	Port    int    `json:"MQ_PORT" validate:"required"`
	Address string `json:"MQ_ADDRESS" validate:"required"`
}

func Get() *Config {
	return instance
}

func init() {
	log := logger.New()
	cm := configmgr.NewConfigManager()
	if err := cm.LoadFromDotEnv(".env"); err != nil {
		log.Fatal(&logger.Log{
			Event:      "config",
			Error:      err,
			TraceID:    "config",
			Additional: map[string]interface{}{"msg": "failed to load .env file"},
		})
	}

	var appConfig AppConfig
	if err := cm.Unmarshal(&appConfig); err != nil {
		log.Fatal(&logger.Log{
			Event:      "config",
			Error:      err,
			TraceID:    "config",
			Additional: map[string]interface{}{"msg": "failed to get app config"},
		})
	}

	var dbConfig DBConfig
	if err := cm.Unmarshal(&dbConfig); err != nil {
		log.Fatal(&logger.Log{
			Event:      "config",
			Error:      err,
			TraceID:    "config",
			Additional: map[string]interface{}{"msg": "failed to get db config"},
		})
	}

	var mqConfig MQConfig
	if err := cm.Unmarshal(&mqConfig); err != nil {
		log.Fatal(&logger.Log{
			Event:      "config",
			Error:      err,
			TraceID:    "config",
			Additional: map[string]interface{}{"msg": "failed to get db config"},
		})
	}

	instance = &Config{
		AppConfig: appConfig,
		DBConfig:  []DBConfig{dbConfig},
		MQConfig:  mqConfig,
	}

	log.Info(&logger.Log{
		Event:      "config",
		Error:      nil,
		TraceID:    "config",
		Additional: map[string]interface{}{"msg": "successfully loaded config"},
	})
}
