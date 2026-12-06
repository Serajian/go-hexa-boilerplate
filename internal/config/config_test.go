package config

import (
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"
)

// required has a value for every key, besides APP_ENV, the app does not start without.
var required = map[string]string{
	envAppName:     "boilerplate",
	envAppPort:     "2020",
	envDB1Host:     "postgres",
	envDB1Port:     "5432",
	envDB1Name:     "games",
	envDB1User:     "app",
	envDB1Password: " a secret ",
	envDB2Host:     "redis",
	envDB2Port:     "6379",
	envMQ1Address:  "kafka",
	envMQ1Port:     "9092",
	envMQ2Address:  "kafka",
	envMQ2Port:     "9092",
	envMQ2GroupID:  "test_group",

	envJWTSignature:       "a signature",
	envFirstAdminUsername: "root",
	envFirstAdminPassword: " a secret ",
}

// from builds a lookup over a fixed environment, so no test touches the real one:
// env, then required for the keys env does not set.
func from(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := env[key]
		if !ok {
			v, ok = required[key]
		}
		return v, ok
	}
}

func TestLoadRejectsARequiredKeyThatIsNotSet(t *testing.T) {
	t.Parallel()
	for key := range required {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			lookup := from(map[string]string{envAppEnv: "local"})
			_, err := load(func(k string) (string, bool) {
				if k == key {
					return "", false
				}
				return lookup(k)
			})
			if n := strings.Count(errText(err), key); n != 1 {
				t.Errorf("load without %s = %v, want an error naming it once, got %d", key, err, n)
			}
		})
	}
}

func TestLoadRejectsARequiredKeyThatIsEmpty(t *testing.T) {
	t.Parallel()
	for key := range required {
		for _, empty := range []string{"", " "} {
			t.Run(key+"="+empty, func(t *testing.T) {
				t.Parallel()
				_, err := load(from(map[string]string{envAppEnv: "local", key: empty}))
				if n := strings.Count(errText(err), key); n != 1 {
					t.Errorf("load with %s=%q = %v, want an error naming it once, got %d",
						key, empty, err, n)
				}
			})
		}
	}
}

func TestLoadKeepsAPasswordAsItIs(t *testing.T) {
	t.Parallel()
	cfg, err := load(from(map[string]string{envAppEnv: "local"}))
	if err != nil {
		t.Fatalf("load = %v, want no error", err)
	}

	if got := cfg.Databases[0].Password; got != " a secret " {
		t.Errorf("database password = %q, want its spaces kept", got)
	}
	if got := cfg.FirstAdmin.Password; got != " a secret " {
		t.Errorf("first admin's password = %q, want its spaces kept", got)
	}
}

func TestLoadReadsTheFirstAdminAndTheJWTSignature(t *testing.T) {
	t.Parallel()
	cfg, err := load(from(map[string]string{envAppEnv: "local"}))
	if err != nil {
		t.Fatalf("load = %v, want no error", err)
	}

	if cfg.FirstAdmin.Username != "root" || string(cfg.JWT.Signature) != "a signature" {
		t.Errorf("first admin %q, signature %q; want root and a signature",
			cfg.FirstAdmin.Username, cfg.JWT.Signature)
	}
}

func TestLoadUsesTheDefaultsForWhatIsNotSet(t *testing.T) {
	t.Parallel()
	cfg, err := load(from(map[string]string{envAppEnv: "local"}))
	if err != nil {
		t.Fatalf("load with only the required keys = %v, want no error", err)
	}

	if cfg.App.IsMaster || cfg.App.Timezone != "Asia/Tehran" {
		t.Errorf("app = %+v, want no master and timezone Asia/Tehran", cfg.App)
	}
	if cfg.Topics.Game.Created != "game.created" {
		t.Errorf("game created topic = %q, want game.created", cfg.Topics.Game.Created)
	}
	if cfg.HTTPServer.ShutdownTimeout != 10*time.Second {
		t.Errorf("http server shutdown %v, want 10s", cfg.HTTPServer.ShutdownTimeout)
	}
	wantMQ := []MQConfig{
		{name: "kafka-producer", typ: "producer", address: "kafka", port: 9092},
		{
			name: "kafka-consumer", typ: "consumer", address: "kafka", port: 9092,
			groupID: "test_group",
		},
	}
	if !slices.Equal(cfg.MQ, wantMQ) {
		t.Errorf("mq = %+v, want %+v", cfg.MQ, wantMQ)
	}
}

func TestLoadReadsTheValuesThatAreSet(t *testing.T) {
	t.Parallel()
	cfg, err := load(from(map[string]string{
		envAppEnv:              "local",
		envAppPort:             "8080",
		envAppIsMaster:         "true",
		envHTTPTimeoutShutdown: "3",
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

func TestLoadRejectsAValueThatIsNotAllowed(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ key, value string }{
		{envAppPort, "0"},
		{envAppPort, "65536"},
		{envDB1Port, "-1"},
		{envDB2Port, "99999"},
		{envMQ1Port, "0"},
		{envMQ2Port, "99999"},
		{envHTTPTimeoutRead, "0"},
		{envHTTPTimeoutWrite, "-1"},
		{envHTTPTimeoutIdle, "0"},
		{envHTTPTimeoutShutdown, "0"},
		{envDB1Type, "mysql"},
		{envDB2Type, ""},
		{envMQ1Type, ""},
		{envMQ2Type, "Consumer"},
		{envMQ1Name, ""},
		{envMQ2Name, ""},
		{envHTTPTrustedProxies, "nginx"},
		{envHTTPTrustedProxies, "10.0.0.9"},
		{envHTTPTrustedProxies, "10.0.0.0/33"},
		{envHTTPTrustedProxies, "10.0.0.0/8 172.16.0.0/12"},
		{envHTTPTrustedProxies, "10.0.0.0/8,nginx"},
		{envHTTPTrustedProxies, "0.0.0.0/0"}, // would trust every client
		{envHTTPTrustedProxies, "::/0"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			t.Parallel()
			_, err := load(from(map[string]string{envAppEnv: "local", tc.key: tc.value}))
			if err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Errorf("load with %s=%q = %v, want an error naming the key",
					tc.key, tc.value, err)
			}
		})
	}
}

func TestLoadAcceptsTheFirstAndLastValueOfARange(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ key, value string }{
		{envAppPort, "1"},
		{envAppPort, "65535"},
		{envHTTPTimeoutRead, "1"},
	} {
		if _, err := load(
			from(map[string]string{envAppEnv: "local", tc.key: tc.value}),
		); err != nil {
			t.Errorf("load with %s=%s = %v, want no error", tc.key, tc.value, err)
		}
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

func TestLoadReadsTheTrustedProxies(t *testing.T) {
	t.Parallel()
	ten, v6 := netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("fd00::/8")
	for value, want := range map[string][]netip.Prefix{
		"":                         nil,
		" ":                        nil,
		"10.0.0.0/8":               {ten},
		" 10.0.0.0/8 , fd00::/8 ,": {ten, v6},
	} {
		cfg, err := load(from(map[string]string{envAppEnv: "local", envHTTPTrustedProxies: value}))
		if err != nil {
			t.Errorf("load with %s=%q = %v, want no error", envHTTPTrustedProxies, value, err)
			continue
		}
		if got := cfg.HTTPServer.TrustedProxies; !slices.Equal(got, want) {
			t.Errorf("%s=%q gives %v, want %v", envHTTPTrustedProxies, value, got, want)
		}
	}
}

func TestLoadReadsHowToConnectToKafka(t *testing.T) {
	t.Parallel()
	cfg, err := load(from(map[string]string{
		envAppEnv:      "local",
		envMQ1Username: "writer", envMQ1Password: " one ", envMQ1SSL: "true",
		envMQ2Username: "reader", envMQ2Password: " two ", envMQ2SSL: "false",
	}))
	if err != nil {
		t.Fatalf("load = %v, want no error", err)
	}

	for i, want := range []MQConfig{
		{username: "writer", password: " one ", ssl: true},
		{username: "reader", password: " two ", ssl: false},
	} {
		got := cfg.MQ[i]
		if got.Username() != want.username || got.Password() != want.password ||
			got.SSL() != want.ssl {
			t.Errorf("MQ %d: username %q, password %q, ssl %v; want %q, %q, %v", i+1,
				got.Username(), got.Password(), got.SSL(), want.username, want.password, want.ssl)
		}
	}
}

func TestLoadRejectsHalfAKafkaLogin(t *testing.T) {
	t.Parallel()
	for set, missing := range map[string]string{
		envMQ1Username: envMQ1Password,
		envMQ1Password: envMQ1Username,
		envMQ2Username: envMQ2Password,
		envMQ2Password: envMQ2Username,
	} {
		_, err := load(from(map[string]string{envAppEnv: "local", set: "x", missing: ""}))
		if err == nil || !strings.Contains(err.Error(), missing+":") {
			t.Errorf("load with %s and no %s = %v, want an error naming %[2]s", set, missing, err)
		}
	}
}
