package jrpc_server

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"sync"
)

type IConnection interface {
	ReadLines(ctx context.Context, lines chan<- []byte) error
	Send(data []byte) error
}

type StdioConnection struct {
	mu sync.Mutex
	w  *bufio.Writer
	r  *bufio.Reader
}

func (sc *StdioConnection) ReadLines(ctx context.Context, lines chan<- []byte) error {
	for {
		line, err := sc.r.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			select {
			case lines <- line:
			case <-ctx.Done():
				return nil
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func (sc *StdioConnection) Send(data []byte) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if _, err := sc.w.Write(data); err != nil {
		return err
	}
	if err := sc.w.WriteByte('\n'); err != nil {
		return err
	}
	return sc.w.Flush()
}

func NewStdioConnection(w io.Writer, r io.Reader) *StdioConnection {
	return &StdioConnection{w: bufio.NewWriter(w), r: bufio.NewReader(r)}
}
