package logging

import (
	"io"
	"log/slog"
	"os"
	"time"
)

var logLevel = new(slog.LevelVar)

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
	return slog.New(slog.NewJSONHandler(logWriter, opts))
}
