package main

import (
	"fmt"
	"log"
	"os"

	go_prsr "github.com/OleksUMD/go-file-context/parser"
	"github.com/creachadair/jrpc2"
	"github.com/creachadair/jrpc2/channel"
	"github.com/creachadair/jrpc2/handler"
)

func main() {
	// Do not mix logger output with Stdout jRPC request/response
	log.SetOutput(os.Stderr)
	handlers := handler.Map{
		"Plugin.Parse.Go": handler.New(go_prsr.ParseGo),
	}
	// Stdin and Stdout wired through the '\n'; it simulates nl mode
	ch := channel.Line(os.Stdin, os.Stdout)

	// 3. Initialize the server with the handlers and the communication channel
	srv := jrpc2.NewServer(handlers, nil)

	// 4. Start the server (this blocks until the channel closes or Vim exits)
	srv.Start(ch)
	if err := srv.Wait(); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}
