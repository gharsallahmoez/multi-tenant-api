package config_test

import (
	"github.com/gharsallahmoez/multi-tenant-api/internal/config"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		expected config.Config
	}{
		{
			name: "default values",
			env:  nil,
			expected: config.Config{
				Server: config.ServerConfig{
					Port:         8080,
					ReadTimeout:  10 * time.Second,
					WriteTimeout: 10 * time.Second,
				},
				JWTSecret:      "dev-secret-test",
				JWTExpiryHours: 24,
				DatabaseDSN:    ":memory:",
				LogLevel:       "info",
				SqlDir:         "sql",
				SeedFile:       "seed/data.json",
			},
		},
		{
			name: "custom values",
			env: map[string]string{
				"PORT":                 "9090",
				"SERVER_READ_TIMEOUT":  "5s",
				"SERVER_WRITE_TIMEOUT": "15s",
				"JWT_SECRET":           "super-secret",
				"JWT_EXPIRY_HOURS":     "48",
				"DATABASE_DSN":         "file:test.db",
				"LOG_LEVEL":            "debug",
				"SQL_DIR":              "custom_sql",
				"SEED_FILE":            "custom_seed.json",
			},
			expected: config.Config{
				Server: config.ServerConfig{
					Port:         9090,
					ReadTimeout:  5 * time.Second,
					WriteTimeout: 15 * time.Second,
				},
				JWTSecret:      "super-secret",
				JWTExpiryHours: 48,
				DatabaseDSN:    "file:test.db",
				LogLevel:       "debug",
				SqlDir:         "custom_sql",
				SeedFile:       "custom_seed.json",
			},
		},
		{
			name: "fallback on invalid types",
			env: map[string]string{
				"PORT":                "invalid-port",
				"SERVER_READ_TIMEOUT": "invalid-duration",
				"JWT_EXPIRY_HOURS":    "invalid-int",
			},
			expected: config.Config{
				Server: config.ServerConfig{
					Port:         8080,
					ReadTimeout:  10 * time.Second,
					WriteTimeout: 10 * time.Second,
				},
				JWTSecret:      "dev-secret-test",
				JWTExpiryHours: 24,
				DatabaseDSN:    ":memory:",
				LogLevel:       "info",
				SqlDir:         "sql",
				SeedFile:       "seed/data.json",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Clearenv()
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			cfg := config.New()
			assert.Equal(t, tt.expected, cfg)
		})
	}
}
