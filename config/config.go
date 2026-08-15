package config

import (
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
	"github.com/joho/godotenv"
)

func init() {
	log.SetPrefix("[config] ")

	stage, err := initStage()
	if err != nil {
		log.Fatal("stage has error:", err)
	}
	log.Println("env_key:", stage.Key())
	log.Println("env_value:", stage.Value())

	if stage.IsLocal() {
		if err = loadDotEnv(); err != nil {
			log.Fatal(err)
		}
		log.Println(".env file loaded")
	}

	app := initAppCFG()
	keys := initKeys()
	jwt := initJWTConfig(app.Name)
	httpServer := initHTTPServerCFG()
	databases := initDatabasesCFG()
	cacheCfg := initCacheConfig()
	mq := initMessageQueueCFG()
	rateLimiter := initRateLimiterCfg()
	instance = &Config{
		app:         app,
		keys:        keys,
		Stage:       stage,
		jwt:         jwt,
		httpServer:  httpServer,
		databases:   databases,
		cache:       cacheCfg,
		mq:          mq,
		rateLimiter: rateLimiter,
	}

	checkInstance()

	log.Println("initialized successfully")
}

func App() *AppConfig {
	return instance.app
}

func Keys() *KeysConst {
	return instance.keys
}

func Stage() *StageENV {
	return instance.Stage
}

func JWT() *JWTConfig { return instance.jwt }

func HTTPServer() *HTTPServerConfig {
	return instance.httpServer
}

func Databases() []DatabaseConfig {
	dst := make([]DatabaseConfig, len(instance.databases))
	copy(dst, instance.databases)
	return dst
}

func Cache() *CacheConfig {
	return instance.cache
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

func RateLimiter() *RateLimiterConfig {
	return instance.rateLimiter
}

var instance *Config

// Config holds the configuration values
type Config struct {
	app         *AppConfig
	keys        *KeysConst
	Stage       *StageENV
	jwt         *JWTConfig
	httpServer  *HTTPServerConfig
	databases   []DatabaseConfig
	cache       *CacheConfig
	mq          []MQConfig
	rateLimiter *RateLimiterConfig
}

func checkInstance() {
	if instance == nil {
		log.Panic("instance not initialized")
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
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
		return errs.InternalErr("get working directory").WithErr(err)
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

	return errs.InternalErr("error loading .env file")
}
