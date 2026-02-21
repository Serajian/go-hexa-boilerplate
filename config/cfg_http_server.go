package config

import (
	"strconv"
	"time"

	"boilerplate/identifiers"
)

// HTTPServerConfig holds configuration settings for httpserver server.
type HTTPServerConfig struct {
	Timeout Timeout `mapstructure:"timeout"`
}

// Timeout holds configuration settings for a timeouts on httpserver server.
type Timeout struct {
	Write    int `mapstructure:"write"`
	Read     int `mapstructure:"read"`
	Idle     int `mapstructure:"idle"`
	Shutdown int `mapstructure:"shutdown"`
}

func (s *HTTPServerConfig) GetAddress() string {
	port := Get().App.Port
	addr := ":" + strconv.Itoa(port)

	return addr
}

func (s *HTTPServerConfig) GetTimeout(key string) time.Duration {
	switch key {
	case identifiers.HttpServerTimeoutWriteKey:
		return time.Duration(Get().HTTPServer.Timeout.Write) * time.Second
	case identifiers.HttpServerTimeoutReadKey:
		return time.Duration(Get().HTTPServer.Timeout.Read) * time.Second
	case identifiers.HttpServerTimeoutIdleKey:
		return time.Duration(Get().HTTPServer.Timeout.Idle) * time.Second
	case identifiers.HttpServerTimeoutShutdownKey:
		return time.Duration(Get().HTTPServer.Timeout.Shutdown) * time.Second
	}
	return time.Duration(0)
}
