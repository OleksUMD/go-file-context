package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogger(t *testing.T) {
	err := os.Setenv("LOG_LEVEL", "debug")
	assert.NoError(t, err)
	writer := io.Discard
	logger := NewLogger(writer)
	assert.NotNil(t, logger)
	assert.True(t, logger.Handler().Enabled(context.Background(), slog.LevelDebug))
	assert.Equal(t, slog.LevelDebug, logLevel.Level())
}

func TestLoggerInvalidLevel(t *testing.T) {
	err := os.Setenv("LOG_LEVEL", "unknown")
	assert.NoError(t, err)
	writer := io.Discard
	logger := NewLogger(writer)
	assert.NotNil(t, logger)
	assert.False(t, logger.Handler().Enabled(context.Background(), slog.LevelDebug))
	assert.True(t, logger.Handler().Enabled(context.Background(), slog.LevelInfo))
	assert.Equal(t, slog.LevelInfo, logLevel.Level())
}

func TestLoggerKeySubstitution(t *testing.T) {
	writer := bytes.Buffer{}
	logger := NewLogger(&writer)
	assert.NotNil(t, logger)
	logger.Info("Test")
	var logInfo struct {
		Severity string `json:"severity"`
	}
	err := json.Unmarshal(writer.Bytes(), &logInfo)
	assert.NoError(t, err)
	assert.Equal(t, logLevel.Level().String(), logInfo.Severity)
}
