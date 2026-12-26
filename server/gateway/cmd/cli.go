package main

import (
	"flag"

	"github.com/OleksUMD/go-file-context/jrpc_server"
	"github.com/OleksUMD/go-file-context/logging"
)

var logLevel string
var logFormat string
var logOutput string
var logMaxFileSize int
var logMaxLifeSpan int
var logBackupCount int
var maxParsers int

func init() {
	flag.StringVar(&logLevel, "log_level", "error", "The log_level (debug|info|warning|error|critical)")
	flag.StringVar(&logFormat, "log_format", "json", "The log_format (text|json)")
	flag.StringVar(&logOutput, "log_output", "stderr", "The log_output - (file|stderr|discard)")
	flag.IntVar(&logMaxFileSize, "log_max_filesize", 10, "The log_max_filesize - a maximal size in megabytes per each log file")
	flag.IntVar(&logMaxLifeSpan, "log_max_lifespan", 30, "The log_max_lifespan - a lifespan of the log files(days)")
	flag.IntVar(&logBackupCount, "log_backup_count", 5, "The log_backup_count - number of  the log files backups")
	flag.IntVar(&maxParsers, "max_parsers", 4, "The max_parsers - the maximum number of simultaneously parsed files.")
}

type Config struct {
	LogCfg    *logging.LoggerConfig
	ServerCfg *jrpc_server.JRPCServerOption
}

func getConfigs() *Config {
	var cfg Config
	flag.Parse()
	logConfigs := &logging.LoggerConfig{}
	logConfigs.Setup(
		logLevel,
		logFormat,
		logOutput,
		&logging.FileRotatorOptions{
			MaxSize:         int64(logMaxFileSize << 20),
			MaxBackups:      logMaxLifeSpan,
			MaxLogsLifespan: logBackupCount,
		},
	)
	srvConfigs := &jrpc_server.JRPCServerOption{MaxInFlight: maxParsers}
	cfg.LogCfg = logConfigs
	cfg.ServerCfg = srvConfigs
	return &cfg
}
