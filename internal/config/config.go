// Package config reads every value the service takes from the environment.
// main calls Load once and hands the parts to bootstrap; nothing else reads
// the environment, and there is no package-level state.
package config

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds every value the service reads from the environment. Fixed
// values live beside the package that uses them, in its const.go.
type Config struct {
	App        AppConfig
	JWT        JWTConfig
	HTTPServer HTTPServerConfig
	Databases  []DatabaseConfig
	MQ         []MQConfig
	Topics     TopicsConfig
	FirstAdmin FirstAdminConfig
}

// Load reads the configuration. The stage comes from the process environment;
// on local, .env is loaded before the rest is read. A value that is set but
// cannot be parsed, or one that is required and missing, is an error: Load
// reports all of them at once, each naming its key.
func Load() (*Config, error) {
	stage, err := readStage(os.LookupEnv)
	if err != nil {
		return nil, err
	}
	if stage.IsLocal() {
		if err := loadDotEnv(); err != nil {
			return nil, err
		}
	}
	return load(os.LookupEnv)
}

// load builds the configuration from lookup; tests pass a map instead of the
// process environment.
func load(lookup func(string) (string, bool)) (*Config, error) {
	stage, err := readStage(lookup)
	if err != nil {
		return nil, err
	}

	e := &env{lookup: lookup}
	app := initAppConfig(e, stage)
	cfg := &Config{
		App:        app,
		JWT:        initJWTConfig(e, app.Name),
		HTTPServer: initHTTPServerConfig(e, app.Port),
		Databases:  initDatabasesConfig(e),
		MQ:         initMQConfig(e),
		Topics:     initTopicsConfig(e),
		FirstAdmin: initFirstAdminConfig(e),
	}
	validate(e, cfg)

	if err := errors.Join(e.errs...); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}

// validate checks the rules that span keys or depend on the stage.
func validate(e *env, cfg *Config) {
	// Swagger is served, behind basic auth, everywhere but prod; local may leave it open.
	if !cfg.App.Stage.IsLocal() && !cfg.App.Stage.IsProd() && cfg.App.AdminToken == "" {
		e.fail(envAppAdminToken, "required on stage "+string(cfg.App.Stage))
	}
}

// env reads keys through lookup and collects every problem instead of
// stopping at the first, or hiding it behind a default.
type env struct {
	lookup func(string) (string, bool)
	errs   []error
}

func (e *env) fail(key, problem string) {
	e.errs = append(e.errs, fmt.Errorf("%s: %s", key, problem))
}

// str returns the value of key, or def when it is not set.
func (e *env) str(key, def string) string {
	if v, ok := e.lookup(key); ok {
		return v
	}
	return def
}

// required returns the value of key, or def when it is not set; an empty value
// is an error, so with an empty def the app does not start without the key.
func (e *env) required(key, def string) string {
	v := strings.TrimSpace(e.str(key, def))
	if v == "" {
		e.fail(key, "must not be empty")
	}
	return v
}

// int returns key as an int, or def when it is unset or empty.
func (e *env) int(key string, def int) int {
	v := strings.TrimSpace(e.str(key, ""))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		e.fail(key, fmt.Sprintf("%q is not an integer", v))
		return def
	}
	return n
}

// port returns key as a TCP port. It has no default: a key that is unset or
// empty is an error.
func (e *env) port(key string) int {
	v := e.required(key, "")
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 65535 {
		e.fail(key, "must be a number between 1 and 65535")
	}
	return n
}

// oneOf returns the value of key, or def when it is not set; a value that is
// not in allowed is an error.
func (e *env) oneOf(key, def string, allowed ...string) string {
	v := strings.TrimSpace(e.str(key, def))
	if !slices.Contains(allowed, v) {
		e.fail(key, "must be one of "+strings.Join(allowed, ", "))
	}
	return v
}

// bool returns key as a bool, or false when it is unset or empty.
func (e *env) bool(key string) bool {
	v := strings.TrimSpace(e.str(key, ""))
	if v == "" {
		return false
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		e.fail(key, fmt.Sprintf("%q is not a boolean", v))
		return false
	}
	return b
}

// networks returns key as a list of networks, separated by commas, or nil when
// it is unset or empty. The network of every address is an error.
func (e *env) networks(key string) []netip.Prefix {
	var list []netip.Prefix
	for v := range strings.SplitSeq(e.str(key, ""), ",") {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		network, err := netip.ParsePrefix(v)
		if err != nil || network.Bits() == 0 {
			e.fail(key, fmt.Sprintf("%q is not a network, such as 10.0.0.0/8 or 10.0.0.9/32", v))
		}
		list = append(list, network)
	}
	return list
}

// loadDotEnv loads the first .env found from the working directory upwards;
// it never overrides a variable the process already has.
func loadDotEnv() error {
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("config: working directory: %w", err)
	}
	for dir := wd; ; dir = filepath.Dir(dir) {
		path := filepath.Join(dir, ".env")
		if _, err := os.Stat(path); err == nil {
			if err := godotenv.Load(path); err != nil {
				return fmt.Errorf("config: load %s: %w", path, err)
			}
			return nil
		}
		if filepath.Dir(dir) == dir {
			return errors.New("config: no .env found on stage local")
		}
	}
}
