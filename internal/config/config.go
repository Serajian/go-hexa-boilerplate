package config

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

func init() {
	log.SetPrefix("[config] ")

	stage, err := initStage()
	if err != nil {
		log.Fatal("stage: ", err)
	}
	log.Println("stage:", stage)

	if stage.IsLocal() {
		if err = loadDotEnv(); err != nil {
			log.Fatal(err)
		}
		log.Println(".env file loaded")
	}

	app := initAppCFG(stage)
	instance = &Config{
		app:        app,
		jwt:        initJWTConfig(app.Name),
		httpServer: initHTTPServerCFG(),
		databases:  initDatabasesCFG(),
		mq:         initMessageQueueCFG(),
	}

	checkInstance()

	log.Println("initialized successfully")
}

func App() *AppConfig { return instance.app }

func JWT() *JWTConfig { return instance.jwt }

func HTTPServer() *HTTPServerConfig { return instance.httpServer }

func Databases() []DatabaseConfig {
	dst := make([]DatabaseConfig, len(instance.databases))
	copy(dst, instance.databases)
	return dst
}

func MQ() []MQConfig {
	dst := make([]MQConfig, len(instance.mq))
	for i := range instance.mq {
		dst[i] = instance.mq[i]
		if instance.mq[i].topics != nil {
			dst[i].topics = append([]string(nil), instance.mq[i].topics...)
		}
	}
	return dst
}

var instance *Config

// Config holds every value the service reads from the environment. Fixed
// values live beside the package that uses them, in its const.go.
type Config struct {
	app        *AppConfig
	jwt        *JWTConfig
	httpServer *HTTPServerConfig
	databases  []DatabaseConfig
	mq         []MQConfig
}

func checkInstance() {
	if instance == nil {
		log.Panic("instance not initialized")
	}
}

func lookupEnv(key string) (string, bool) { return os.LookupEnv(key) }

func getEnv(key, defaultValue string) string {
	if value, exists := lookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("invalid int for %s=%q, using default=%d: %v", key, valueStr, defaultValue, err)
		return defaultValue
	}
	return value
}

// getEnvAsList splits a comma-separated value; empty items are dropped.
func getEnvAsList(key string) []string {
	var out []string
	for _, v := range strings.Split(getEnv(key, ""), ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		log.Printf("invalid bool for %s=%q, using default=%v: %v", key, valueStr, defaultValue, err)
		return defaultValue
	}
	return value
}

func loadDotEnv() error {
	if err := godotenv.Load(); err == nil {
		return nil
	}

	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	for dir := wd; ; dir = filepath.Dir(dir) {
		envPath := filepath.Join(dir, ".env")
		if _, statErr := os.Stat(envPath); statErr == nil {
			if loadErr := godotenv.Load(envPath); loadErr == nil {
				return nil
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}

	return errors.New("error loading .env file")
}
