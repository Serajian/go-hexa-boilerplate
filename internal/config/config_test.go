package config

import (
	"strings"
	"testing"
	"time"
)

// from builds a lookup over a fixed environment, so no test touches the real one.
func from(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := env[key]
		return v, ok
	}
}

func TestLoadUsesTheDefaultsWhenOnlyTheStageIsSet(t *testing.T) {
	t.Parallel()
	cfg, err := load(from(map[string]string{envAppEnv: "local"}))
	if err != nil {
		t.Fatalf("load with only APP_ENV=local = %v, want no error", err)
	}

	if cfg.App.Stage != StageLocal || cfg.App.Name != "boilerplate" || cfg.App.Port != 2020 {
		t.Errorf("app = %+v, want stage local, name boilerplate, port 2020", cfg.App)
	}
	if cfg.Topics.Game.Created != "game.created" {
		t.Errorf("game created topic = %q, want game.created", cfg.Topics.Game.Created)
	}
	if cfg.HTTPServer.Address() != ":2020" || cfg.HTTPServer.ShutdownTimeout != 10*time.Second {
		t.Errorf(
			"http server address %q shutdown %v, want :2020 and 10s",
			cfg.HTTPServer.Address(),
			cfg.HTTPServer.ShutdownTimeout,
		)
	}
}

func TestLoadReadsTheValuesThatAreSet(t *testing.T) {
	t.Parallel()
	cfg, err := load(from(map[string]string{
		envAppEnv:              "local",
		envAppPort:             "8080",
		envAppIsMaster:         "true",
		envHTTPTimeoutShutdown: "3",
		envMQ1Topics:           " a, ,b ",
	}))
	if err != nil {
		t.Fatalf("load = %v, want no error", err)
	}

	if cfg.HTTPServer.Address() != ":8080" || !cfg.App.IsMaster {
		t.Errorf(
			"address %q master %v, want :8080 and true",
			cfg.HTTPServer.Address(),
			cfg.App.IsMaster,
		)
	}
	if cfg.HTTPServer.ShutdownTimeout != 3*time.Second {
		t.Errorf("shutdown = %v, want 3s", cfg.HTTPServer.ShutdownTimeout)
	}
	if got := cfg.MQ[0].Topics(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("topics = %q, want [a b] with blanks dropped", got)
	}
}

func TestLoadRejectsAMissingOrUnknownStage(t *testing.T) {
	t.Parallel()
	for _, env := range []map[string]string{{}, {envAppEnv: "staging"}} {
		if _, err := load(from(env)); err == nil || !strings.Contains(err.Error(), envAppEnv) {
			t.Errorf("load(%v) = %v, want an error naming %s", env, err, envAppEnv)
		}
	}
}

func TestLoadRejectsAValueItCannotParseInsteadOfUsingTheDefault(t *testing.T) {
	t.Parallel()
	_, err := load(from(map[string]string{
		envAppEnv:              "local",
		envHTTPTimeoutShutdown: "1O",
	}))

	if err == nil || !strings.Contains(err.Error(), envHTTPTimeoutShutdown) {
		t.Errorf("load with %s=1O = %v, want an error naming the key", envHTTPTimeoutShutdown, err)
	}
}

func TestLoadReportsEveryBadValueAtOnce(t *testing.T) {
	t.Parallel()
	_, err := load(from(map[string]string{
		envAppEnv:      "local",
		envAppPort:     "abc",
		envAppIsMaster: "yes please",
		envDB1Port:     "54321x",
	}))

	for _, key := range []string{envAppPort, envAppIsMaster, envDB1Port} {
		if n := strings.Count(errText(err), key); n != 1 {
			t.Errorf("load = %v, want %s named once among all the bad values, got %d", err, key, n)
		}
	}
}

func TestLoadRequiresTheAdminTokenWhereSwaggerIsServed(t *testing.T) {
	t.Parallel()
	for _, stage := range []string{"test", "dev"} {
		_, err := load(from(map[string]string{envAppEnv: stage}))
		if err == nil || !strings.Contains(err.Error(), envAppAdminToken) {
			t.Errorf(
				"stage %s without %s: load = %v, want an error naming it",
				stage,
				envAppAdminToken,
				err,
			)
		}
	}
}

func TestLoadDoesNotRequireTheAdminTokenOnLocalOrProd(t *testing.T) {
	t.Parallel()
	for _, stage := range []string{"local", "prod"} {
		if _, err := load(from(map[string]string{envAppEnv: stage})); err != nil {
			t.Errorf("stage %s without %s: load = %v, want no error", stage, envAppAdminToken, err)
		}
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestLoadRejectsAnEmptyTopicName(t *testing.T) {
	t.Parallel()
	_, err := load(from(map[string]string{envAppEnv: "local", envTopicGameCreated: " "}))
	if err == nil || !strings.Contains(err.Error(), envTopicGameCreated) {
		t.Errorf("load = %v, want an error naming %s", err, envTopicGameCreated)
	}
}

func TestLoadRejectsADrainNoShorterThanTheShutdownTimeout(t *testing.T) {
	t.Parallel()
	_, err := load(from(map[string]string{
		envAppEnv:              "local",
		envHTTPTimeoutShutdown: "5",
		envHTTPShutdownDrain:   "5",
	}))

	if err == nil || !strings.Contains(err.Error(), envHTTPShutdownDrain) {
		t.Errorf("load with drain 5s and shutdown 5s = %v, want an error naming %s",
			err, envHTTPShutdownDrain)
	}
}

func TestLoadReadsADrainShorterThanTheShutdownTimeout(t *testing.T) {
	t.Parallel()
	cfg, err := load(from(map[string]string{
		envAppEnv:              "local",
		envHTTPTimeoutShutdown: "10",
		envHTTPShutdownDrain:   "5",
	}))
	if err != nil {
		t.Fatalf("load = %v, want no error", err)
	}

	if cfg.HTTPServer.ShutdownDrain != 5*time.Second {
		t.Errorf("drain = %v, want 5s", cfg.HTTPServer.ShutdownDrain)
	}
}
