package config

import (
	"os"

	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
)

type StageENV struct {
	key   string
	value string
	local string
	test  string
	dev   string
	prod  string
}

func initStage() (*StageENV, error) {
	k, v, err := getEnvKeyAndValue()
	if err != nil {
		return nil, err
	}

	return &StageENV{
		key:   k,
		value: v,
		local: "local",
		test:  "test",
		dev:   "dev",
		prod:  "prod",
	}, nil
}

func (cfg *StageENV) Key() string {
	return cfg.key
}

func (cfg *StageENV) Value() string {
	return cfg.value
}

func (cfg *StageENV) IsLocal() bool {
	return cfg.value == cfg.local
}

func (cfg *StageENV) IsTest() bool {
	return cfg.value == cfg.test
}

func (cfg *StageENV) IsDev() bool {
	return cfg.value == cfg.dev
}

func (cfg *StageENV) IsProd() bool {
	return cfg.value == cfg.prod
}

func getEnvKeyAndValue() (string, string, error) {
	appEnv, ok := os.LookupEnv("APP_ENV")
	if ok {
		return "APP_ENV", appEnv, nil
	}

	bartEnv, ok := os.LookupEnv("BART_ENV")
	if ok {
		return "BART_ENV", bartEnv, nil
	}

	return "", "", errs.InternalErr("env variable not set")
}
