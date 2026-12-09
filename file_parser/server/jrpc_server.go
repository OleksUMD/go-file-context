package jrpc_server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"runtime"
	"runtime/debug"
	"sync"

	"github.com/OleksUMD/go-file-context/request"
	"github.com/OleksUMD/go-file-context/response"
)

type Handler func(ctx context.Context, params *request.ParseFileRequest) (*response.ParserResponse, error)

type Server struct {
	handlers    map[string]Handler // read-only after Serve starts
	logger      *slog.Logger
	maxInFlight int
	mu          sync.Mutex
	wg          sync.WaitGroup
	lines       chan []byte
	writer      *lineWriter
	reader      *lineReader
}

type lineWriter struct {
	w *bufio.Writer
}

type lineReader struct {
	r *bufio.Reader
}

type JRPCServerOption struct {
	MaxInFlight int
}

func NewServer(logger *slog.Logger, in io.Reader, out io.Writer, opts JRPCServerOption) *Server {
	w := &lineWriter{w: bufio.NewWriter(out)}
	r := &lineReader{r: bufio.NewReader(in)}
	maxInFlight := runtime.GOMAXPROCS(0)
	if opts.MaxInFlight > 0 {
		maxInFlight = opts.MaxInFlight
	}
	return &Server{
		handlers:    make(map[string]Handler),
		logger:      logger,
		lines:       make(chan []byte),
		writer:      w,
		reader:      r,
		maxInFlight: maxInFlight,
	}
}

// RegisterMethod must be called before Run/Serve (the map is not locked).
func (s *Server) RegisterMethod(method string, h Handler) {
	s.handlers[method] = h
	s.logger.Debug("Registered handler", "method", method)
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
		readErr <- s.reader.readLines(ctx, s.lines)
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
				if err := s.write(resp); err != nil {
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

// readLines is the only reader of `in`. It also delivers a final line that
// lacks a trailing newline. A goroutine blocked in Read on stdin cannot be
// interrupted; it dies with the process.
func (lr *lineReader) readLines(ctx context.Context, lines chan<- []byte) error {
	for {
		line, err := lr.r.ReadBytes('\n')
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

// process turns one input line into zero or one output line (nil = no reply).
func (s *Server) process(ctx context.Context, line []byte) []byte {
	line = bytes.TrimSpace(line)
	switch {
	case !json.Valid(line):
		return s.encode(NewErrorResponse(nil, NewInvalidJsonError("unparsable JSON")))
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
		return s.encode(NewErrorResponse(nil, NewInvalidRequestError(err.Error())))
	}
	if len(raws) == 0 {
		return s.encode(NewErrorResponse(nil, NewInvalidRequestError("empty batch")))
	}
	resps := make([]*Response, 0, len(raws))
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
func (s *Server) processMessage(ctx context.Context, raw json.RawMessage) *Response {
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		return NewErrorResponse(nil, NewInvalidRequestError(err.Error()))
	}
	if verr := req.Validate(); verr != nil {
		return NewErrorResponse(req.ID, verr)
	}
	h, ok := s.handlers[req.Method]
	if !ok {
		if req.IsNotification() {
			return nil
		}
		return NewErrorResponse(req.ID, NewMethodNotFoundError(req.Method))
	}

	result, err := s.call(ctx, h, req.Params)

	if req.IsNotification() {
		if err != nil {
			s.logger.Error("notification failed", "method", req.Method, "err", err)
		}
		return nil
	}
	if err != nil {
		return NewErrorResponse(req.ID, toRPCError(err))
	}
	return NewSuccessResponse(req.ID, result)
}

func (s *Server) write(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writer.write(data)
}

func (s *Server) call(ctx context.Context, h Handler, params *request.ParseFileRequest) (res *response.ParserResponse, err error) {
	defer func() {
		if p := recover(); p != nil {
			s.logger.Error("handler panic", "panic", p, "stack", string(debug.Stack()))
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	// TODO: Implement caching with TTL
	return h(ctx, params)
}

func (s *Server) encode(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		s.logger.Error("marshal response failed", "err", err)
		return nil
	}
	return b
}

func toRPCError(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return NewInternalError(err)
}

func (lw *lineWriter) write(data []byte) error {
	if _, err := lw.w.Write(data); err != nil {
		return err
	}
	if err := lw.w.WriteByte('\n'); err != nil {
		return err
	}
	return lw.w.Flush()
}
