package config

import (
	"strconv"
	"time"
)

// HTTPServerConfig holds configuration settings for httpserver server.
type HTTPServerConfig struct {
	timeout timeout
}

// timeout holds configuration settings for a timeouts on httpserver server.
type timeout struct {
	write    int
	read     int
	idle     int
	shutdown int
}

func (s *HTTPServerConfig) Address() string {
	port := App().Port()
	return ":" + strconv.Itoa(port)
}

func (s *HTTPServerConfig) WriteTimeout() time.Duration {
	return time.Duration(s.timeout.write) * time.Second
}

func (s *HTTPServerConfig) ReadTimeout() time.Duration {
	return time.Duration(s.timeout.read) * time.Second
}

func (s *HTTPServerConfig) IdleTimeout() time.Duration {
	return time.Duration(s.timeout.idle) * time.Second
}

func (s *HTTPServerConfig) ShutdownTimeout() time.Duration {
	return time.Duration(s.timeout.shutdown) * time.Second
}

func initHTTPServerCFG() *HTTPServerConfig {
	return &HTTPServerConfig{
		timeout: timeout{
			write:    getEnvAsInt(envHTTPTimeoutWrite, 10),
			read:     getEnvAsInt(envHTTPTimeoutRead, 10),
			idle:     getEnvAsInt(envHTTPTimeoutIdle, 10),
			shutdown: getEnvAsInt(envHTTPTimeoutShutdown, 10),
		},
	}
}
