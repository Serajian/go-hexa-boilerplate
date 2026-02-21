package identifiers

const (
	AppNameKey       string = "APP_NAME"
	AppIsMasterKey   string = "APP_IS_MASTER"
	AppDebugKey      string = "APP_DEBUG"
	AppLogLevelKey   string = "APP_LOG_LEVEL"
	AppLogCallerSkip string = "APP_LOG_CALLER_SKIP"
	AppPortKey       string = "APP_PORT"
	AppSecretSaltKey string = "APP_SECRET_SALT_KEY"
)

const (
	HttpServerTimeoutWriteKey    string = "HTTP_SERVER_TIMEOUT_WRITE"
	HttpServerTimeoutReadKey     string = "HTTP_SERVER_TIMEOUT_READ"
	HttpServerTimeoutIdleKey     string = "HTTP_SERVER_TIMEOUT_IDLE"
	HttpServerTimeoutShutdownKey string = "HTTP_SERVER_TIMEOUT_SHUTDOWN"
)

const (
	StageKey      string = "BART_ENV"
	LocalStageKey string = "local"
	DevStageKey   string = "dev"
	ProdStageKey  string = "prod"
)
