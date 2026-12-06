package config

const (
	envAppEnv        string = "APP_ENV"
	envAppName       string = "APP_NAME"
	envAppIsMaster   string = "APP_IS_MASTER"
	envAppLogLevel   string = "APP_LOG_LEVEL"
	envAppPort       string = "APP_PORT"
	envAppAdminToken string = "APP_ADMIN_TOKEN"
	envAppTimezone   string = "APP_TIMEZONE"
)

const (
	envHTTPTimeoutWrite    string = "HTTP_SERVER_TIMEOUT_WRITE"
	envHTTPTimeoutRead     string = "HTTP_SERVER_TIMEOUT_READ"
	envHTTPTimeoutIdle     string = "HTTP_SERVER_TIMEOUT_IDLE"
	envHTTPTimeoutShutdown string = "HTTP_SERVER_TIMEOUT_SHUTDOWN"
	envHTTPShutdownDrain   string = "HTTP_SERVER_SHUTDOWN_DRAIN"
	envHTTPTrustedProxies  string = "HTTP_SERVER_TRUSTED_PROXIES"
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
	envMQ1SSL      string = "MQ_1_SSL"

	// MQ 2
	envMQ2Name     string = "MQ_2_NAME"
	envMQ2Type     string = "MQ_2_TYPE"
	envMQ2Port     string = "MQ_2_PORT"
	envMQ2Address  string = "MQ_2_ADDRESS"
	envMQ2GroupID  string = "MQ_2_GROUP_ID"
	envMQ2Username string = "MQ_2_USERNAME"
	envMQ2Password string = "MQ_2_PASSWORD"
	envMQ2SSL      string = "MQ_2_SSL"

	// Topics, one key per topic, named after its event
	envTopicGameCreated string = "MQ_TOPIC_GAME_CREATED"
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

const (
	envFirstAdminUsername string = "FIRST_ADMIN_USERNAME"
	envFirstAdminPassword string = "FIRST_ADMIN_PASSWORD"
)
