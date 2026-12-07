package jrpc_server

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/OleksUMD/go-file-context/logging"
	"github.com/stretchr/testify/assert"
)

func TestJRPCNotification(t *testing.T) {
	ctx := context.Background()
	// notification request
	sr := strings.NewReader("{\"jsonrpc\": \"2.0\", \"id\": \"hello\", \"method\": \"foobar\"}\n")
	sw := bytes.Buffer{}
	err := runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	fmt.Println("Response", string(sw.Bytes()))
	assert.NoError(t, err)
}

func TestJRPCSingleRequest_Success(t *testing.T) {
	//
}

func TestJRPCSingleRequest_InvalidJson(t *testing.T) {
	//
}

func TestJRPCSingleRequest_InvalidBody(t *testing.T) {
	//
}

func TestJRPCBatchRequest_Success(t *testing.T) {
	//
}

func TestJRPCBatchRequest_InvalidJson(t *testing.T) {
	//
}

func TestJRPCBatchRequest_InvalidBody(t *testing.T) {
	//
}

func runServer(ctx context.Context, r io.Reader, w io.Writer) error {
	log := logging.NewLogger(os.Stderr)
	server := NewServer(log, r, w, JRPCServerOption{})
	return server.Run(ctx)
}
