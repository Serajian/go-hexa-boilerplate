package config

import (
	"strconv"
	"time"
)

// HTTPServerConfig holds the settings of the HTTP server. ShutdownTimeout also
// bounds the shutdown of the whole app.
type HTTPServerConfig struct {
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

func (s HTTPServerConfig) Address() string { return ":" + strconv.Itoa(s.Port) }

func initHTTPServerConfig(e *env, port int) HTTPServerConfig {
	seconds := func(key string) time.Duration { return time.Duration(e.int(key, 10)) * time.Second }
	return HTTPServerConfig{
		Port:            port,
		ReadTimeout:     seconds(envHTTPTimeoutRead),
		WriteTimeout:    seconds(envHTTPTimeoutWrite),
		IdleTimeout:     seconds(envHTTPTimeoutIdle),
		ShutdownTimeout: seconds(envHTTPTimeoutShutdown),
	}
}
