package config

import "errors"

// AppConfig is the configuration of the app itself, stage included.
type AppConfig struct {
	Name       string
	Stage      Stage
	IsMaster   bool
	Debug      bool
	LogLevel   string // trace, debug, info, warn, error; empty: by stage
	Port       int
	SecretSalt string
	AdminToken string // basic-auth password of the Swagger UI outside local
	Timezone   string // IANA name; scheduled jobs run in it
}

// Stage is the deployment stage, read from APP_ENV.
type Stage string

const (
	StageLocal Stage = "local"
	StageTest  Stage = "test"
	StageDev   Stage = "dev"
	StageProd  Stage = "prod"
)

func (s Stage) IsLocal() bool { return s == StageLocal }
func (s Stage) IsTest() bool  { return s == StageTest }
func (s Stage) IsDev() bool   { return s == StageDev }
func (s Stage) IsProd() bool  { return s == StageProd }

func readStage(lookup func(string) (string, bool)) (Stage, error) {
	v, ok := lookup(envAppEnv)
	if !ok {
		return "", errors.New(envAppEnv + " is not set")
	}
	switch s := Stage(v); s {
	case StageLocal, StageTest, StageDev, StageProd:
		return s, nil
	default:
		return "", errors.New(envAppEnv + " must be one of local, test, dev, prod; got " + v)
	}
}

func initAppConfig(e *env, stage Stage) AppConfig {
	return AppConfig{
		Name:       e.str(envAppName, "boilerplate"),
		Stage:      stage,
		IsMaster:   e.bool(envAppIsMaster, false),
		Debug:      e.bool(envAppDebug, false),
		LogLevel:   e.str(envAppLogLevel, ""),
		Port:       e.int(envAppPort, 2020),
		SecretSalt: e.str(envAppSecretSalt, ""),
		AdminToken: e.str(envAppAdminToken, ""),
		Timezone:   e.str(envAppTimezone, "Asia/Tehran"),
	}
}
