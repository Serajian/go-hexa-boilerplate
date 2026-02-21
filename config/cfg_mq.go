package config

// MQConfig holds configuration settings for the message queue.
type MQConfig struct {
	Name     string   `mapstructure:"name"`
	Type     string   `mapstructure:"type"`
	Port     int      `mapstructure:"port"`
	Address  string   `mapstructure:"address"`
	GroupID  string   `mapstructure:"group_id"`
	Topics   []string `mapstructure:"topics"`
	Username string   `mapstructure:"username"`
	Password string   `mapstructure:"password"`
}
