package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogger(t *testing.T) {
	level := &slog.LevelVar{}
	level.Set(slog.LevelDebug)
	opts := &LoggerConfig{Output: LogOutputDiscard, Level: level}
	logger := NewLogger(opts)
	assert.NotNil(t, logger)
	assert.True(t, logger.Handler().Enabled(context.Background(), slog.LevelDebug))
	assert.Equal(t, slog.LevelDebug, opts.Level.Level())
}

func TestLoggerInvalidLevel(t *testing.T) {
	opts := &LoggerConfig{Output: LogOutputDiscard}
	logger := NewLogger(opts)
	assert.NotNil(t, logger)
	assert.False(t, logger.Handler().Enabled(context.Background(), slog.LevelDebug))
	assert.True(t, logger.Handler().Enabled(context.Background(), slog.LevelError))
	assert.Equal(t, defaultLogLevel, opts.Level)
}

func TestLoggerKeySubstitution(t *testing.T) {
	writer := bytes.Buffer{}
	opts := &LoggerConfig{Format: LogJsonFmt}
	defaultLogWriter = &writer
	logger := NewLogger(opts)
	assert.NotNil(t, logger)
	logger.Error("Test")
	var logInfo struct {
		Severity string `json:"severity"`
	}
	err := json.Unmarshal(writer.Bytes(), &logInfo)
	assert.NoError(t, err)
	assert.Equal(t, opts.Level.Level().String(), logInfo.Severity)
}
