package config

import (
	"os"
	"strconv"
)

type Config struct {
	RedisAddr      string
	RedisPass      string
	ServerPort     string
	ProcessorCount int
	PollInterval   int // milliseconds

	// Priority aging configuration
	AgingEnabled      bool
	AgingIntervalSec  int // How often to run aging check
	AgingStaleAfterSec int // Seconds before a job is considered stale
	AgingBoostAmount  int // Priority boost per aging cycle
}

func Load() *Config {
	return &Config{
		RedisAddr:      getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPass:      getEnv("REDIS_PASSWORD", ""),
		ServerPort:     getEnv("SERVER_PORT", "8080"),
		ProcessorCount: getEnvInt("PROCESSOR_COUNT", 5),
		PollInterval:   getEnvInt("POLL_INTERVAL_MS", 500),

		// Priority aging defaults
		AgingEnabled:       getEnvBool("AGING_ENABLED", true),
		AgingIntervalSec:   getEnvInt("AGING_INTERVAL_SEC", 10),
		AgingStaleAfterSec: getEnvInt("AGING_STALE_AFTER_SEC", 30),
		AgingBoostAmount:   getEnvInt("AGING_BOOST_AMOUNT", 2),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
