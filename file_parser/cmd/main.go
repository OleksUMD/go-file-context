package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/OleksUMD/go-file-context/logging"
	go_prsr "github.com/OleksUMD/go-file-context/parser"
	jrpc_server "github.com/OleksUMD/go-file-context/server"
)

func main() {
	logger := logging.NewLogger(os.Stderr)
	serv := jrpc_server.NewServer(logger)
	serv.RegisterMethod("Plugin.Parse.Go", go_prsr.ParseGo)
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
		syscall.SIGINT,
		syscall.SIGKILL,
	)
	defer stop()

	serv.Run(ctx)

}
