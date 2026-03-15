package logger_test

import (
	"github.com/gharsallahmoez/multi-tenant-api/internal/logger"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateLogger(t *testing.T) {
	originalDefault := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(originalDefault)
	})

	tests := []struct {
		name     string
		levelStr string
	}{
		{"debug level", "debug"},
		{"info level", "info"},
		{"warn level", "warn"},
		{"error level", "error"},
		{"unknown level", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := logger.CreateLogger(tt.levelStr)
			assert.NotNil(t, log)
			// Assert that the global logger was updated
			assert.Equal(t, log, slog.Default())
		})
	}
}
