package jrpc_server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"runtime"
	"sync"
	"time"

	"github.com/OleksUMD/go-file-context/resolver"
	"github.com/OleksUMD/go-file-context/types"
)

type Server struct {
	notificationHandlers map[string]types.NotificationHandler
	resolver             resolver.IResolver
	clients              map[string]bool
	logger               *slog.Logger
	maxInFlight          int
	wg                   sync.WaitGroup
	mu                   sync.Mutex
	lines                chan []byte
	clientsEmpty         chan bool
	conn                 IConnection
}

type JRPCServerOption struct {
	MaxInFlight int
}

func NewServer(logger *slog.Logger, in io.Reader, out io.Writer, opts JRPCServerOption) *Server {
	conn := NewStdioConnection(out, in)
	resolver := resolver.NewParserResolver(logger)
	maxInFlight := runtime.GOMAXPROCS(0)
	if opts.MaxInFlight > 0 {
		maxInFlight = opts.MaxInFlight
	}
	return &Server{
		notificationHandlers: make(map[string]types.NotificationHandler),
		logger:               logger,
		lines:                make(chan []byte),
		clientsEmpty:         make(chan bool, 1),
		clients:              make(map[string]bool),
		conn:                 conn,
		resolver:             resolver,
		maxInFlight:          maxInFlight,
	}
}

func (s *Server) Run(ctx context.Context) error {
	return s.serve(ctx)
}

func (s *Server) serve(parent context.Context) error {
	s.logger.Info("Starting server")
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)

	readErr := make(chan error, 1)
	go func() {
		readErr <- s.conn.ReadLines(ctx, s.lines)
		close(s.lines)
	}()

	sem := make(chan struct{}, s.maxInFlight)

loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case line, ok := <-s.lines:
			if !ok { // EOF: stop accepting, but let in-flight work finish
				break loop
			}
			select { // backpressure
			case sem <- struct{}{}:
			case <-ctx.Done():
				break loop
			}
			s.wg.Go(func() {
				defer func() { <-sem }()
				resp := s.process(ctx, line)
				if resp == nil {
					return
				}
				if err := s.send(resp); err != nil {
					s.logger.Error("write failed, shutting down", "err", err)
					cancel(err)
				}
			})
		}
	}
	s.wg.Wait()
	s.logger.Info("Server stopped")

	select {
	case err := <-readErr: // reader finished (EOF or read error)
		return err
	default:
		return context.Cause(ctx) // cancelled by signal or write failure
	}
}

// process turns one input line into zero or one output line (nil = no reply).
func (s *Server) process(ctx context.Context, line []byte) []byte {
	line = bytes.TrimSpace(line)
	switch {
	case !json.Valid(line):
		return s.encode(types.NewErrorResponse(nil, types.NewInvalidJsonError("unparsable JSON")))
	case line[0] == '[':
		return s.processBatch(ctx, line)
	default:
		if resp := s.processMessage(ctx, line); resp != nil {
			return s.encode(resp)
		}
		return nil
	}
}

func (s *Server) processBatch(ctx context.Context, line []byte) []byte {
	var raws []json.RawMessage
	if err := json.Unmarshal(line, &raws); err != nil {
		return s.encode(types.NewErrorResponse(nil, types.NewInvalidRequestError(err.Error())))
	}
	if len(raws) == 0 {
		return s.encode(types.NewErrorResponse(nil, types.NewInvalidRequestError("empty batch")))
	}
	resps := make([]*types.Response, 0, len(raws))
	for _, raw := range raws {
		if r := s.processMessage(ctx, raw); r != nil {
			resps = append(resps, r)
		}
	}
	if len(resps) == 0 { // all notifications: spec says send nothing
		return nil
	}
	return s.encode(resps)
}

// processMessage handles exactly one request object; nil means "no response".
func (s *Server) processMessage(ctx context.Context, raw json.RawMessage) *types.Response {
	var req types.Request
	if err := json.Unmarshal(raw, &req); err != nil {
		return types.NewErrorResponse(nil, types.NewInvalidRequestError(err.Error()))
	}
	if req.IsNotification() {
		return s.resolveNotification(ctx, &req)
	}
	return s.resolver.Resolve(ctx, &req)
}

func (s *Server) resolveNotification(ctx context.Context, req *types.Request) *types.Response {
	if req.Method == "Client.LifeEvent" {
		var params types.ClientNotification
		err := json.Unmarshal(req.Params, &params)
		if err != nil {
			s.logger.Error("Invalid notification params", "params", string(req.Params))
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		switch params.Event {
		case types.ClientStart:
			s.clients[params.ClientId] = true
		case types.ClientStop:
			s.clients[params.ClientId] = false
		}
	}
	return nil
}

func (s *Server) ActiveClients() bool {
	var stillActive bool
	for {
		if len(s.clients) == 0 {
			continue
		}
		for _, v := range s.clients {
			if v {
				stillActive = true
			}
		}
		if stillActive {
			time.Sleep(time.Millisecond * 500)
			continue
		}
		return stillActive
	}
}

func (s *Server) send(data []byte) error {
	return s.conn.Send(data)
}

func (s *Server) encode(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		s.logger.Error("marshal response failed", "err", err)
		return nil
	}
	return b
}
