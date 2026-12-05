package config

import "errors"

// AppConfig is the configuration of the app itself, stage included.
type AppConfig struct {
	Name          string
	Stage         Stage
	IsMaster      bool
	Debug         bool
	LogLevel      int
	LogCallerSkip int
	Port          int
	SecretSalt    string
	AdminToken    string // basic-auth password of the Swagger UI outside local
	Timezone      string // IANA name; scheduled jobs run in it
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

func initStage() (Stage, error) {
	v, ok := lookupEnv(envAppEnv)
	if !ok {
		v, ok = lookupEnv(envAppEnvFallback)
	}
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

func initAppCFG(stage Stage) *AppConfig {
	return &AppConfig{
		Name:          getEnv(envAppName, "boilerplate"),
		Stage:         stage,
		IsMaster:      getEnvAsBool(envAppIsMaster, false),
		Debug:         getEnvAsBool(envAppDebug, false),
		LogLevel:      getEnvAsInt(envAppLogLevel, 0),
		LogCallerSkip: getEnvAsInt(envAppLogCallerSkip, 3),
		Port:          getEnvAsInt(envAppPort, 2020),
		SecretSalt:    getEnv(envAppSecretSalt, ""),
		AdminToken:    getEnv(envAppAdminToken, ""),
		Timezone:      getEnv(envAppTimezone, "Asia/Tehran"),
	}
}
