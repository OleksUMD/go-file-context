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
	Level        *slog.LevelVar
	Format       string
	Output       string
	WriterConfig *FileRotatorOptions
}

func (lo *LoggerConfig) CleanupLogsDir(ctx context.Context) {
	writer, ok := defaultLogWriter.(*FileRotatorWriter)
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

func (lo *LoggerConfig) Setup(level, format, output string, fileOpts *FileRotatorOptions) {
	format = strings.ToLower(strings.TrimSpace(format))
	level = strings.ToLower(strings.TrimSpace(level))
	output = strings.ToLower(strings.TrimSpace(output))
	logLevel := new(slog.LevelVar)
	if err := logLevel.UnmarshalText([]byte(level)); err != nil {
		fmt.Fprintf(
			os.Stderr,
			"invalid log level %q. Switched to the 'error' level. Traceback: %v\n",
			level,
			err,
		)
		logLevel = defaultLogLevel
	}
	if format != LogJsonFmt && format != LogTxtFmt {
		fmt.Fprintf(
			os.Stderr,
			"invalid log output format %q. Switched to the 'json' format.\n",
			format,
		)
		format = LogJsonFmt
	}
	if output != LogOutputFile && output != LogOutputErr && output != LogOutputDiscard {
		fmt.Fprintf(
			os.Stderr,
			"invalid log output writer %q. Switched to the 'Stderr' writer.\n",
			output,
		)
		output = LogOutputErr
	}
	lo.Format = format
	lo.Output = output
	lo.Level = logLevel
	lo.WriterConfig = fileOpts

	var err error
	switch lo.Output {
	case LogOutputFile:
		logWriter := NewFileRotatorWriter(fileOpts)
		err = logWriter.Setup()
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to initialize the log's file writer. Switched to the Stderr. Traceback: %v\n", err)
			return
		}
		defaultLogWriter = logWriter
	case LogOutputDiscard:
		defaultLogWriter = io.Discard
	default:
		defaultLogWriter = os.Stderr
	}
}
