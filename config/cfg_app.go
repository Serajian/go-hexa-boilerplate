package config

type AppConfig struct {
	Name          string `mapstructure:"name"`
	IsMaster      bool   `mapstructure:"is_master"`
	Debug         bool   `mapstructure:"debug"`
	LogLevel      string `mapstructure:"log_level"`
	LogCallerSkip int    `mapstructure:"log_caller_skip"`
	Port          int    `mapstructure:"port"`
	SecretSalt    string `mapstructure:"secret_salt"`
}
