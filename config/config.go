package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func init() {
	log.SetPrefix("[config] ")

	stage := initStage()
	if os.Getenv(stage.Key) == stage.Local {
		if err := godotenv.Load(); err != nil {
			log.Panic("error loading .env file")
		}
		log.Println(".env file loaded")
	}

	app := initAppCFG()
	keys := initKeys()
	jwt := initJWTConfig(app.Name)
	httpServer := initHTTPServerCFG()
	databases := initDatabasesCFG()
	cache := initCacheConfig()
	mq := initMessageQueueCFG()
	rateLimiter := initRateLimiterCfg()
	instance = &Config{
		app:         app,
		keys:        keys,
		Stage:       stage,
		jwt:         jwt,
		httpServer:  httpServer,
		databases:   databases,
		cache:       cache,
		mq:          mq,
		rateLimiter: rateLimiter,
	}

	log.Println("initialized successfully")
}

func App() *AppConfig {
	checkInstance()

	return instance.app
}

func Keys() *KeysConst {
	checkInstance()

	return instance.keys
}

func Stage() *StageENV {
	checkInstance()

	return instance.Stage
}

func JWT() *JWTConfig { return instance.jwt }

func HTTPServer() *HTTPServerConfig {
	checkInstance()

	return instance.httpServer
}

func Databases() []DatabaseConfig {
	checkInstance()

	dst := make([]DatabaseConfig, len(instance.databases))
	copy(dst, instance.databases)
	return dst
}

func Cache() *CacheConfig {
	checkInstance()

	return instance.cache
}

func MQ() []MQConfig {
	checkInstance()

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
	checkInstance()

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
