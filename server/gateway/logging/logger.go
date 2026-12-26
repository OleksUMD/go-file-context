package logging

import (
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
)

const (
	LogJsonFmt       string = "json"
	LogTxtFmt        string = "text"
	LogOutputFile    string = "file"
	LogOutputErr     string = "stderr"
	LogOutputDiscard string = "discard"
)

var defaultLogLevel = new(slog.LevelVar)
var clientId string = "unknown"
var defaultLogWriter io.Writer

func init() {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	clientId = id.String()
	defaultLogLevel.Set(slog.LevelError)
	defaultLogWriter = os.Stderr
}

func NewLogger(logOpts *LoggerConfig) *slog.Logger {
	if logOpts.Level == nil {
		logOpts.Level = defaultLogLevel
	}
	handler := getLogHandler(logOpts)
	logger := slog.New(handler)
	logger = logger.With("client_id", clientId)
	return logger
}

func getLogHandler(logOpts *LoggerConfig) slog.Handler {
	var handler slog.Handler
	handlerOpts := &slog.HandlerOptions{
		Level:     logOpts.Level,
		AddSource: true,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.LevelKey {
				a.Key = "severity"
			}
			if a.Key == slog.TimeKey && len(groups) == 0 {
				a.Key = "timestamp"
				a.Value = slog.StringValue(a.Value.Time().UTC().Format(time.RFC3339))
			}
			return a
		},
	}
	switch logOpts.Format {
	case LogJsonFmt:
		handler = slog.NewJSONHandler(defaultLogWriter, handlerOpts)
	default:
		handler = slog.NewTextHandler(defaultLogWriter, handlerOpts)
	}
	return handler
}
