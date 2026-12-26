package logging

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfigSetup(t *testing.T) {
	// setup
	// another setup
	cfg := &LoggerConfig{Output: LogOutputDiscard}
	level, format, output := "INFO", "json", "discard"
	maxSize, maxLife, backupCount := int64(1), 1, 1
	cfg.Setup(
		level,
		format,
		output,
		&FileRotatorOptions{
			MaxSize:         maxSize,
			MaxLogsLifespan: maxLife,
			MaxBackups:      backupCount,
		},
	)
	assert.Equal(t, io.Discard, defaultLogWriter)
	assert.Equal(t, format, cfg.Format)
	assert.Equal(t, output, cfg.Output)
	assert.Equal(t, slog.LevelInfo, cfg.Level.Level())
}

func TestConfigSetupUnknownValues(t *testing.T) {
	cfg := &LoggerConfig{Output: LogOutputDiscard}
	level, format, output := "unknown", "unknown", "unknown"
	maxSize, maxLife, backupCount := int64(1), 1, 1
	cfg.Setup(
		level,
		format,
		output,
		&FileRotatorOptions{
			MaxSize:         maxSize,
			MaxLogsLifespan: maxLife,
			MaxBackups:      backupCount,
		},
	)
	assert.Equal(t, os.Stderr, defaultLogWriter)
	assert.Equal(t, LogJsonFmt, cfg.Format)
	assert.Equal(t, LogOutputErr, cfg.Output)
	assert.Equal(t, defaultLogLevel, cfg.Level)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg.CleanupLogsDir(ctx)
}

func TestConfigSetupFileWriterWithoutDir(t *testing.T) {
	cfg := &LoggerConfig{Output: LogOutputDiscard}
	level, format, output := "error", "json", "file"
	maxSize, maxLife, backupCount := int64(1), 1, 1
	cfg.Setup(
		level,
		format,
		output,
		&FileRotatorOptions{
			MaxSize:         maxSize,
			MaxLogsLifespan: maxLife,
			MaxBackups:      backupCount,
			Discard:         true,
		},
	)
	assert.NotEqual(t, os.Stderr, defaultLogWriter)
	assert.NotEqual(t, io.Discard, defaultLogWriter)
	assert.Equal(t, LogJsonFmt, cfg.Format)
	assert.Equal(t, LogOutputFile, cfg.Output)
	assert.Equal(t, defaultLogLevel, cfg.Level)
	fw, ok := defaultLogWriter.(*FileRotatorWriter)
	assert.True(t, ok)
	payload := "Test Payload"
	n, err := fw.Write([]byte(payload))
	assert.NoError(t, err)
	assert.Equal(t, len(payload), n)
	err = fw.Close()
	assert.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg.CleanupLogsDir(ctx)
}

func TestConfigSetupFileWriterWithDir(t *testing.T) {
	cfg := &LoggerConfig{Output: LogOutputDiscard}
	level, format, output := "error", "json", "file"
	maxSize, maxLife, backupCount := int64(1), 1, 1
	cfg.Setup(
		level,
		format,
		output,
		&FileRotatorOptions{
			MaxSize:         maxSize,
			MaxLogsLifespan: maxLife,
			MaxBackups:      backupCount,
			Discard:         false,
			LogFilesBaseDir: "tmp-test",
		},
	)
	assert.NotEqual(t, os.Stderr, defaultLogWriter)
	assert.NotEqual(t, io.Discard, defaultLogWriter)
	assert.Equal(t, LogJsonFmt, cfg.Format)
	assert.Equal(t, LogOutputFile, cfg.Output)
	assert.Equal(t, defaultLogLevel, cfg.Level)
	fw, ok := defaultLogWriter.(*FileRotatorWriter)
	assert.True(t, ok)
	n, err := fw.Write([]byte(""))
	assert.NoError(t, err)
	assert.Zero(t, n)

}

func TestConfigSetupFileWriterCleanup(t *testing.T) {
	cfg := &LoggerConfig{Output: LogOutputDiscard}
	level, format, output := "error", "json", "file"
	maxSize, maxLife, backupCount := int64(1), 1, 1
	cfg.Setup(
		level,
		format,
		output,
		&FileRotatorOptions{
			MaxSize:         maxSize,
			MaxLogsLifespan: maxLife,
			MaxBackups:      backupCount,
			Discard:         false,
			LogFilesBaseDir: "tmp-test",
		},
	)
	fw, ok := defaultLogWriter.(*FileRotatorWriter)
	assert.True(t, ok)
	n, err := fw.Write([]byte(""))
	assert.NoError(t, err)
	assert.Zero(t, n)

	err = createDirsFiles(fw.LogsDir(), false)
	assert.NoError(t, err)
	err = cleanupLogsDir(context.Background(), fw.LogsDir(), fw.LogLifeSpan())
	assert.NoError(t, err)
	err = cleanupLogsDir(context.Background(), fw.LogsDir(), fw.LogLifeSpan())
	assert.NoError(t, err)
	err = createDirsFiles(fw.LogsDir(), true)
	assert.NoError(t, err)
	cfg.CleanupLogsDir(context.Background())
	ctxCn, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg.CleanupLogsDir(ctxCn)

}

func createDirsFiles(path string, withInvalid bool) error {
	f1, err := os.Create(filepath.Join(path, "test_file_1.txt"))
	if err != nil {
		return err
	}
	f1.Write([]byte("test data"))

	f2, err := os.Create(filepath.Join(path, "test_file_2.txt"))
	if err != nil {
		return err
	}
	f2.Write([]byte("test data"))
	err = f1.Close()
	if err != nil {
		return err
	}
	err = f2.Close()
	if err != nil {
		return err
	}
	// invalid date
	if withInvalid {
		err = os.Mkdir(filepath.Join(path, "2022-31-31"), os.FileMode(os.O_RDWR))
		if err != nil {
			if errors.Is(err, os.ErrExist) {
				return nil
			}
			return err
		}
	}
	err = os.Mkdir(filepath.Join(path, "2022-01-01"), os.FileMode(os.O_RDONLY))
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return nil
		}
		return err
	}

	return nil
}
