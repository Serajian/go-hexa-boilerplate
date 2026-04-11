package config

import "os"

type StageENV struct {
	key   string
	local string
	dev   string
	prod  string
}

func initStage() *StageENV {
	return &StageENV{
		key:   "BART_ENV",
		local: "local",
		dev:   "dev",
		prod:  "prod",
	}
}

func (cfg *StageENV) IsLocal() bool {
	return os.Getenv(cfg.key) == cfg.local
}

func (cfg *StageENV) IsDev() bool {
	return os.Getenv(cfg.key) == cfg.dev
}

func (cfg *StageENV) IsProd() bool {
	return os.Getenv(cfg.key) == cfg.prod
}
