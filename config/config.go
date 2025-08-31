package config

import (
	"boilerplate/pkg/logger"

	"github.com/Serajian/go-configmgr/configmgr"
)

var instance *Config

type Config struct {
	AppConfig AppConfig  `json:"app" yaml:"app"`
	DBConfig  []DBConfig `json:"databases" yaml:"databases"`
	MQConfig  MQConfig   `json:"mq" yaml:"mq"`
}

type AppConfig struct {
	Name     string `json:"name" validate:"required" yaml:"name"`
	Port     int    `json:"port" validate:"required" yaml:"port"`
	Debug    bool   `json:"debug" default:"true" yaml:"debug"`
	IsMaster bool   `json:"is_master" validate:"required" yaml:"is_master"`
}

type DBConfig struct {
	Name     string `json:"name" validate:"required" yaml:"name"`
	Type     string `json:"type" validate:"required" yaml:"type"`
	User     string `json:"user" validate:"required" yaml:"user"`
	Password string `json:"password" validate:"required" yaml:"password"`
	Host     string `json:"host" validate:"required" yaml:"host"`
	Port     int    `json:"port" validate:"required" yaml:"port"`
	SSL      bool   `json:"ssl"  yaml:"ssl"`
}

type MQConfig struct {
	Name    string `json:"name" validate:"required" yaml:"name"`
	Port    int    `json:"port" validate:"required" yaml:"port"`
	Address string `json:"address" validate:"required" yaml:"address"`
}

func Get() *Config {
	return instance
}

func init() {
	log := logger.New()
	cm := configmgr.NewConfigManager()

	if err := cm.LoadFromFile(DefaultCFGPath); err != nil {
		log.Fatal(&logger.Log{
			Event:      "config",
			Error:      err,
			TraceID:    "config",
			Additional: map[string]interface{}{"msg": "failed to load config file"},
		})
	}

	var cfg Config
	if err := cm.Unmarshal(&cfg); err != nil {
		log.Fatal(&logger.Log{
			Event:      "config",
			Error:      err,
			TraceID:    "config",
			Additional: map[string]interface{}{"msg": "failed to unmarshal config"},
		})
	}

	instance = &cfg

	log.Info(&logger.Log{
		Event:      "config",
		Error:      nil,
		TraceID:    "config",
		Additional: map[string]interface{}{"msg": "successfully loaded config"},
	})
}
