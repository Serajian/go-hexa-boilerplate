package config

const (
	envAppEnv           string = "APP_ENV"
	envAppEnvFallback   string = "BART_ENV" // read when APP_ENV is unset
	envAppName          string = "APP_NAME"
	envAppIsMaster      string = "APP_IS_MASTER"
	envAppDebug         string = "APP_DEBUG"
	envAppLogLevel      string = "APP_LOG_LEVEL"
	envAppLogCallerSkip string = "APP_LOG_CALLER_SKIP"
	envAppPort          string = "APP_PORT"
	envAppSecretSalt    string = "APP_SECRET_SALT"
	envAppAdminToken    string = "APP_ADMIN_TOKEN"
	envAppTimezone      string = "APP_TIMEZONE"
)

const (
	envHTTPTimeoutWrite    string = "HTTP_SERVER_TIMEOUT_WRITE"
	envHTTPTimeoutRead     string = "HTTP_SERVER_TIMEOUT_READ"
	envHTTPTimeoutIdle     string = "HTTP_SERVER_TIMEOUT_IDLE"
	envHTTPTimeoutShutdown string = "HTTP_SERVER_TIMEOUT_SHUTDOWN"
)

const (
	// MQ 1
	envMQ1Name     string = "MQ_1_NAME"
	envMQ1Type     string = "MQ_1_TYPE"
	envMQ1Port     string = "MQ_1_PORT"
	envMQ1Address  string = "MQ_1_ADDRESS"
	envMQ1GroupID  string = "MQ_1_GROUP_ID"
	envMQ1Username string = "MQ_1_USERNAME"
	envMQ1Password string = "MQ_1_PASSWORD"
	envMQ1Topics   string = "MQ_1_TOPICS"

	// MQ 2
	envMQ2Name     string = "MQ_2_NAME"
	envMQ2Type     string = "MQ_2_TYPE"
	envMQ2Port     string = "MQ_2_PORT"
	envMQ2Address  string = "MQ_2_ADDRESS"
	envMQ2GroupID  string = "MQ_2_GROUP_ID"
	envMQ2Username string = "MQ_2_USERNAME"
	envMQ2Password string = "MQ_2_PASSWORD"
	envMQ2Topics   string = "MQ_2_TOPICS"
)

const (
	// DB 1
	envDB1Type     string = "DATABASE_1_TYPE"
	envDB1Host     string = "DATABASE_1_HOST"
	envDB1Name     string = "DATABASE_1_NAME"
	envDB1Port     string = "DATABASE_1_PORT"
	envDB1User     string = "DATABASE_1_USER"
	envDB1Password string = "DATABASE_1_PASSWORD"
	envDB1SSL      string = "DATABASE_1_SSL"

	// DB 2
	envDB2Type     string = "DATABASE_2_TYPE"
	envDB2Host     string = "DATABASE_2_HOST"
	envDB2Port     string = "DATABASE_2_PORT"
	envDB2Password string = "DATABASE_2_PASSWORD"
)

const (
	envJWTSignature     string = "JWT_SIGNATURE"
	envJWTLeeway        string = "JWT_LEEWAY"
	envJWTValidDuration string = "JWT_VALID_DURATION"
)
