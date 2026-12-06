package main

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/OleksUMD/go-file-context/logging"
	go_prsr "github.com/OleksUMD/go-file-context/parser"
	jrpc_server "github.com/OleksUMD/go-file-context/server"
)

func main() {
	// TODO: delete this comment. Just test for github/actions
	logger := logging.NewLogger(os.Stderr)
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	opts := jrpc_server.JRPCServerOption{MaxInFlight: 4}
	serv := jrpc_server.NewServer(logger, reader, writer, opts)
	serv.RegisterMethod("Plugin.Parse.Go", go_prsr.ParseGo)
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
		syscall.SIGKILL,
	)
	defer stop()

	if err := serv.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("Server stopped with an error", "err", err)
		os.Exit(1)
	}

}
