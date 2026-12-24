package logging

import (
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
)

var logLevel = new(slog.LevelVar)
var clientId string = "unknown"

func init() {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	clientId = id.String()
}

func NewLogger(logWriter io.Writer) *slog.Logger {
	if s := os.Getenv("LOG_LEVEL"); s != "" {
		if err := logLevel.UnmarshalText([]byte(s)); err != nil {
			logLevel.Set(slog.LevelInfo)
		}
	}
	opts := &slog.HandlerOptions{
		Level:     logLevel,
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
	logger := slog.New(slog.NewJSONHandler(logWriter, opts))
	logger = logger.With("client_id", clientId)
	return logger
}
