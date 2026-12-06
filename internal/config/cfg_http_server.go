package config

import (
	"net/netip"
	"strconv"
	"time"
)

// HTTPServerConfig holds the settings of the HTTP server. ShutdownTimeout also
// bounds the shutdown of the whole app. ShutdownDrain is how long the server
// keeps answering after readiness turns 503, so a load balancer stops routing
// here first; it is spent inside ShutdownTimeout, so it must be shorter.
// TrustedProxies are the networks of the proxies in front of the app, whose word
// for a client's address is taken.
type HTTPServerConfig struct {
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	ShutdownDrain   time.Duration
	TrustedProxies  []netip.Prefix
}

func (s HTTPServerConfig) Address() string { return ":" + strconv.Itoa(s.Port) }

func initHTTPServerConfig(e *env, port int) HTTPServerConfig {
	seconds := func(key string) time.Duration {
		n := e.int(key, 10)
		if n < 1 { // net/http takes 0 as no timeout at all
			e.fail(key, "must be at least 1")
		}
		return time.Duration(n) * time.Second
	}
	cfg := HTTPServerConfig{
		Port:            port,
		ReadTimeout:     seconds(envHTTPTimeoutRead),
		WriteTimeout:    seconds(envHTTPTimeoutWrite),
		IdleTimeout:     seconds(envHTTPTimeoutIdle),
		ShutdownTimeout: seconds(envHTTPTimeoutShutdown),
		ShutdownDrain:   time.Duration(e.int(envHTTPShutdownDrain, 0)) * time.Second,
		TrustedProxies:  e.networks(envHTTPTrustedProxies),
	}
	if cfg.ShutdownDrain > 0 && cfg.ShutdownDrain >= cfg.ShutdownTimeout {
		e.fail(envHTTPShutdownDrain, "must be shorter than "+envHTTPTimeoutShutdown)
	}
	return cfg
}
