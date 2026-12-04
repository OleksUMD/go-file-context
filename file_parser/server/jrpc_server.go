package jrpc_server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"sync"
)

type Handler func(params json.RawMessage) (any, error)

type Server struct {
	handlers map[string]Handler
	logger   *slog.Logger
	wg       sync.WaitGroup
	mu       sync.Mutex
	reader   *bufio.Reader
	writer   *bufio.Writer
}

func NewServer(logger *slog.Logger) *Server {

	return &Server{
		handlers: make(map[string]Handler),
		logger:   logger,
		reader:   bufio.NewReader(os.Stdin),
		writer:   bufio.NewWriter(os.Stdout),
	}
}

func (s *Server) RegisterMethod(method string, handler Handler) {
	s.handlers[method] = handler
	s.logger.Debug("Registered handler", "method", method)
}

func (s *Server) handleRequest(req *Request) *Response {
	s.logger.Debug("Handling request")
	if err := req.Validate(); err != nil {
		var jsonErr *Error
		if errors.As(err, &jsonErr) {
			return NewErrorResponse(req.ID, jsonErr)
		}
		return NewErrorResponse(req.ID, NewInternalError(err))
	}

	handler, ok := s.handlers[req.Method]
	if !ok {
		return NewErrorResponse(req.ID, NewMethodNotFoundError(req.Method))
	}

	result, err := handler(req.Params)
	if err != nil {
		var jsonErr *Error
		if errors.As(err, &jsonErr) {
			return NewErrorResponse(req.ID, jsonErr)
		}
		return NewErrorResponse(req.ID, NewInternalError(err))
	}

	return NewSuccessResponse(result, req.ID)
}

func (s *Server) handleBatchRequests(data []byte) {
	var rawReqs []json.RawMessage
	if err := json.Unmarshal(data, &rawReqs); err != nil {
		s.logger.Error("[server.handleBatchRequests] deserialize batch requests failed: ", "err", err)
		res, err := json.Marshal(NewErrorResponse(nil, NewParseError(err)))
		if err != nil {
			s.logger.Error("[server.handleBatchRequests] serialize batch error response failed: ", "err", err)
			return
		}
		s.sendResponse(res)
		return
	}
	var resps []Response
	for _, rreq := range rawReqs {
		var req Request
		if err := json.Unmarshal(rreq, &req); err != nil {
			s.logger.Error("[server.handleBatchRequests] deserialize batch requests failed: ", "err", err)
			res := NewErrorResponse(nil, NewParseError(err))
			resps = append(resps, *res)
			continue
		}

		if req.IsNotification() {
			continue
		}
		res := s.handleRequest(&req)
		resps = append(resps, *res)

	}
	resBytes, err := json.Marshal(resps)
	if err != nil {
		s.logger.Error("[server.handleSingleRequest] serializer response failed: ", "err", err)
		return
	}
	s.sendResponse(resBytes)
}

func (s *Server) handleSingleRequest(data []byte) {
	var req Request
	if err := json.Unmarshal(data, &req); err != nil {
		res, err := json.Marshal(NewErrorResponse(nil, NewParseError(err)))
		if err != nil {
			s.logger.Error("[server.handleSingleRequest] deserialize request failed: ", "err", err)
			return
		}
		s.sendResponse(res)
	}
	if req.IsNotification() {
		return
	}
	res := s.handleRequest(&req)
	resBytes, err := json.Marshal(res)
	if err != nil {
		s.logger.Error("[server.handleSingleRequest] serializer response failed: ", "err", err)
		return
	}
	s.sendResponse(resBytes)
}

func (s *Server) Run(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	s.wg.Go(func() {
		s.serve(ctx)
	})
	defer cancel()
	s.wg.Wait()
}

func (s *Server) serve(ctx context.Context) {
	s.logger.Info("Starting server on stdio")

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Shutting down server")
			return
		default:
		}
		line, err := s.reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				s.logger.Info("EOF received, shutting down server")
				return
			}
			s.logger.Error("unable to read from stdin", "err", err)
			return
		}
		if len(line) == 0 {
			continue
		}
		s.logger.Debug("Received request")
		switch line[0] {
		case '[':
			s.wg.Go(func() {
				s.handleBatchRequests(line)
			})
			continue
		case '{':
			s.wg.Go(func() {
				s.handleSingleRequest(line)
			})
		default:
			res, err := json.Marshal(NewErrorResponse(nil, NewParseError(err)))
			if err != nil {
				s.logger.Error("[server] failed to serializer error response: ", "err", err)
				continue
			}
			s.sendResponse(res)
		}
	}
}

func (s *Server) sendResponse(data []byte) {
	var err error
	s.logger.Debug("Sending response")
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err = s.writer.Write(data)
	if err != nil {
		s.logger.Error("[server.sendResponse]  failed to write to the response buffer: ", "err", err)
	}
	err = s.writer.WriteByte('\n')
	if err != nil {
		s.logger.Error("[server.sendResponse] failed to write to the response buffer: ", "err", err)
	}
	err = s.writer.Flush()
	if err != nil {
		s.logger.Error("[server.sendResponse] failed to flush response buffer: ", "err", err)
	}
}
