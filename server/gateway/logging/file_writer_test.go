package logging

import (
	"io"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFileWriterNew(t *testing.T) {
	fw := NewFileRotatorWriter(nil)
	assert.Equal(t, 5, fw.maxBackups)
	assert.False(t, fw.discard)
}

func TestFileWriterWithDir(t *testing.T) {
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
	assert.NotNil(t, fw.currentLogFile)
	assert.True(t, ok)
	payload := "Test Payload"
	n, err := fw.Write([]byte(payload))
	assert.NoError(t, err)
	assert.Equal(t, len(payload), n)
	assert.Equal(t, int64(n), fw.currentFileSize)
	logsDir := fw.LogsDir()
	assert.Contains(t, logsDir, cfg.WriterConfig.LogFilesBaseDir)
	logLife := fw.LogLifeSpan()
	expLife := time.Hour * 24 * time.Duration(fw.maxLogsLifespan)
	assert.Equal(t, expLife, logLife)
	file, err := fw.openOrCreate()
	assert.NoError(t, err)
	assert.Equal(t, fw.currentLogFile, file)

	fw.backupCount = 0
	fw.maxBackups = 0
	_, err = fw.openOrCreate()
	assert.Equal(t, 1, fw.backupCount)
	assert.NoError(t, err)

	fw.discard = true
	file, err = fw.create()
	assert.NoError(t, err)
	assert.Nil(t, file)
	fw.discard = false

	oldPath := fw.logFilesPath
	fw.logFilesPath = "unknown/path"
	file, err = fw.create()
	assert.NotNil(t, err)
	assert.Nil(t, file)
	fw.logFilesPath = oldPath

	err = fw.Close()
	assert.NoError(t, err)
}
