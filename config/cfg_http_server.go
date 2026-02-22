package config

import (
	"strconv"
	"time"

	"boilerplate/identifiers"
)

// HTTPServerConfig holds configuration settings for httpserver server.
type HTTPServerConfig struct {
	timeout timeout `mapstructure:"timeout"`
}

// Timeout holds configuration settings for a timeouts on httpserver server.
type timeout struct {
	write    int `mapstructure:"write"`
	read     int `mapstructure:"read"`
	idle     int `mapstructure:"idle"`
	shutdown int `mapstructure:"shutdown"`
}

func (s *HTTPServerConfig) GetAddress() string {
	port := Get().App.Port()
	addr := ":" + strconv.Itoa(port)

	return addr
}

func (s *HTTPServerConfig) GetTimeout(key string) time.Duration {
	switch key {
	case identifiers.HttpServerTimeoutWriteKey:
		return time.Duration(Get().HTTPServer.timeout.write) * time.Second
	case identifiers.HttpServerTimeoutReadKey:
		return time.Duration(Get().HTTPServer.timeout.read) * time.Second
	case identifiers.HttpServerTimeoutIdleKey:
		return time.Duration(Get().HTTPServer.timeout.idle) * time.Second
	case identifiers.HttpServerTimeoutShutdownKey:
		return time.Duration(Get().HTTPServer.timeout.shutdown) * time.Second
	}
	return time.Duration(0)
}
