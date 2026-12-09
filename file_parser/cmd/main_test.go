package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"os"
	"testing"
	"time"

	jrpc_server "github.com/OleksUMD/go-file-context/server"
	"github.com/stretchr/testify/assert"
)

func TestEntrypoint(t *testing.T) {
	inR, inW, err := os.Pipe()
	if err != nil {
		log.Fatal(err)
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		log.Fatal(err)
	}
	_, errW, err := os.Pipe()
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := inW.Close(); err != nil {
			return
		}
		if err := outW.Close(); err != nil {
			return
		}
		if err := errW.Close(); err != nil {
			return
		}
	}()
	origStdin := os.Stdin
	origStdout := os.Stdout
	origStderr := os.Stderr
	os.Stdin = inR
	os.Stdout = outW
	os.Stderr = errW

	defer func() {
		os.Stdin = origStdin
		os.Stdout = origStdout
		os.Stderr = origStderr
	}()
	done := make(chan struct{})
	go func() {
		defer close(done)
		main()
	}()
	inW.WriteString("{\"jsonrpc\": \"2.0\", \"id\": \"1\", \"method\": \"notification\"}\n")
	inW.Close()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("main did not return after stdin was closed")
	}
	outW.Close()
	reader := bufio.NewReader(outR)
	data, err := io.ReadAll(reader)
	assert.NoError(t, err)
	var resp jrpc_server.Response
	err = json.Unmarshal(data, &resp)
	assert.NoError(t, err)
	assert.NotNil(t, resp.ID)
	assert.Equal(t, "2.0", resp.JSONRPC)
	assert.Equal(t, "1", *resp.ID)
}
