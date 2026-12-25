package main

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/OleksUMD/go-file-context/jrpc_server"
	"github.com/OleksUMD/go-file-context/logging"
)

func main() {

	cfg := getConfigs()
	logger := logging.NewLogger(cfg.LogCfg)
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	serv := jrpc_server.NewServer(logger, reader, writer, cfg.ServerCfg)
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
		syscall.SIGKILL,
	)
	cfg.LogCfg.CleanupLogsDir(ctx)
	if err := serv.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("Server stopped with an error", "err", err)
		stop()
		os.Exit(1)
	}
	defer stop()
}
