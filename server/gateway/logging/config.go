package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

type LoggerConfig struct {
	Level       *slog.LevelVar
	Format      string
	Output      string
	MaxFileSize int
	MaxLifeSpan int
	BackupCount int
	writer      io.Writer
}

func (lo *LoggerConfig) GetWriter() io.Writer {
	if lo.writer == nil {
		lo.SetWriter(nil)
	}
	return lo.writer
}

func (lo *LoggerConfig) SetWriter(lw io.Writer) {
	if lw != nil {
		lo.writer = lw
		return
	}
	var logWriter io.Writer
	var err error
	switch lo.Output {
	case LogOutputFile:
		logWriter, err = NewFileRotatorWriter(
			&FileRotatorOptions{
				maxBackups:      lo.BackupCount,
				maxSize:         int64(lo.MaxFileSize << 20),
				maxLogsLifespan: lo.MaxLifeSpan,
			},
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to initialize the log's file writer. Switched to the Stderr. Traceback: %v\n", err)
			logWriter = os.Stderr
		}
	case LogOutputDiscard:
		logWriter = io.Discard
	default:
		logWriter = os.Stderr
	}
	lo.writer = logWriter
}

func (lo *LoggerConfig) CleanupLogsDir(ctx context.Context) {
	if lo.writer == os.Stderr || lo.writer == io.Discard {
		return
	}
	writer, ok := lo.writer.(*FileRotatorWriter)
	if !ok {
		fmt.Fprintln(os.Stderr, "failed to cleanup logs directory due to invalid writer object")
		return
	}
	path := writer.LogsDir()
	life := writer.LogLifeSpan()
	go func() {
		err := cleanupLogsDir(ctx, path, life)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to cleanup logs directory: %v\n", err)
		}
	}()
}
func (lo *LoggerConfig) Setup(level, format, output string, maxSize, maxLife, backupCount int) {
	format = strings.ToLower(strings.TrimSpace(format))
	level = strings.ToLower(strings.TrimSpace(level))
	output = strings.ToLower(strings.TrimSpace(output))
	if maxSize < 0 {
		maxSize = 0
	}
	if maxLife < 0 {
		maxLife = 0
	}
	if backupCount < 0 {
		backupCount = 0
	}
	if err := defaultLogLevel.UnmarshalText([]byte(level)); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"invalid log level %q. Switched to the 'error' level. Traceback: %v\n",
			level,
			err,
		)
		defaultLogLevel.Set(slog.LevelError)
	}
	if format != LogJsonFmt && format != LogTxtFmt {
		fmt.Fprintf(
			os.Stderr,
			"invalid log output format %q. Switched to the 'json' format.\n",
			format,
		)
		format = LogJsonFmt
	}
	if output != LogOutputFile && output != LogOutputErr {
		fmt.Fprintf(
			os.Stderr,
			"invalid log output writer %q. Switched to the 'Stderr' writer.\n",
			output,
		)
		output = LogOutputErr
	}
	lo.Format = format
	lo.Output = output
	lo.Level = defaultLogLevel
	lo.BackupCount = backupCount
	lo.MaxFileSize = maxSize
	lo.MaxLifeSpan = maxLife
	lo.SetWriter(nil)
}
