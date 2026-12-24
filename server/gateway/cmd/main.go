package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/OleksUMD/go-file-context/jrpc_server"
	"github.com/OleksUMD/go-file-context/logging"
)

func main() {
	fileRotator, err := logging.NewFileRotatorWriter(&logging.FileRotatorOptions{})
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := fileRotator.Close(); err != nil {
			log.Fatal(err)
		}
	}()
	logger := logging.NewLogger(fileRotator)
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	opts := jrpc_server.JRPCServerOption{MaxInFlight: 4}
	serv := jrpc_server.NewServer(logger, reader, writer, opts)
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
		syscall.SIGKILL,
	)
	go func() {
		err := logging.CleanupLogsDir(ctx, fileRotator.LogsDir(), fileRotator.LogLifeSpan())
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to cleanup logs directory: %v\n", err)
		}
	}()

	if err := serv.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("Server stopped with an error", "err", err)
		stop()
		os.Exit(1)
	}
	defer stop()
}
