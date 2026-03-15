package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server         ServerConfig
	JWTSecret      string
	JWTExpiryHours int
	DatabaseDSN    string
	LogLevel       string
	SqlDir         string
	SeedFile       string
}

type ServerConfig struct {
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// New initialize the config.
func New() Config {
	return Config{
		Server: ServerConfig{
			Port:         getEnvInt("PORT", 8080),
			ReadTimeout:  getEnvDuration("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout: getEnvDuration("SERVER_WRITE_TIMEOUT", 10*time.Second),
		},
		JWTSecret:      getEnv("JWT_SECRET", "dev-secret-test"),
		JWTExpiryHours: getEnvInt("JWT_EXPIRY_HOURS", 24),
		DatabaseDSN:    getEnv("DATABASE_DSN", ":memory:"),
		LogLevel:       getEnv("LOG_LEVEL", "info"),
		SqlDir:         getEnv("SQL_DIR", "sql"),
		SeedFile:       getEnv("SEED_FILE", "seed/data.json"),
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
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
