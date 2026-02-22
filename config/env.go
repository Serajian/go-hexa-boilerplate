package config

const (
	envAppName          = "APP_NAME"
	envAppIsMaster      = "APP_IS_MASTER"
	envAppDebug         = "APP_DEBUG"
	envAppLogLevel      = "APP_LOG_LEVEL"
	envAppLogCallerSkip = "APP_LOG_CALLER_SKIP"
	envAppPort          = "APP_PORT"
	envAppSecretSalt    = "APP_SECRET_SALT_KEY"
)

const (
	envHTTPTimeoutWrite    = "HTTP_SERVER_TIMEOUT_WRITE"
	envHTTPTimeoutRead     = "HTTP_SERVER_TIMEOUT_READ"
	envHTTPTimeoutIdle     = "HTTP_SERVER_TIMEOUT_IDLE"
	envHTTPTimeoutShutdown = "HTTP_SERVER_TIMEOUT_SHUTDOWN"
)

const (
	// MQ 1
	envMQ1Name     = "MQ_1_NAME"
	envMQ1Type     = "MQ_1_TYPE"
	envMQ1Port     = "MQ_1_PORT"
	envMQ1Address  = "MQ_1_ADDRESS"
	envMQ1GroupID  = "MQ_1_GROUP_ID"
	envMQ1Username = "MQ_1_USERNAME"
	envMQ1Password = "MQ_1_PASSWORD"

	// MQ 2
	envMQ2Name     = "MQ_2_NAME"
	envMQ2Type     = "MQ_2_TYPE"
	envMQ2Port     = "MQ_2_PORT"
	envMQ2Address  = "MQ_2_ADDRESS"
	envMQ2GroupID  = "MQ_2_GROUP_ID"
	envMQ2Username = "MQ_2_USERNAME"
	envMQ2Password = "MQ_2_PASSWORD"
)

const (
	// DB 1
	envDB1Type     = "DATABASE_1_TYPE"
	envDB1Host     = "DATABASE_1_HOST"
	envDB1Name     = "DATABASE_1_NAME"
	envDB1Port     = "DATABASE_1_PORT"
	envDB1User     = "DATABASE_1_USER"
	envDB1Password = "DATABASE_1_PASSWORD"
	envDB1SSL      = "DATABASE_1_SSL"

	// DB 2
	envDB2Type     = "DATABASE_2_TYPE"
	envDB2Host     = "DATABASE_2_HOST"
	envDB2Port     = "DATABASE_2_PORT"
	envDB2Password = "DATABASE_2_PASSWORD"
)
