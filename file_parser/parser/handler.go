package go_parser

import (
	"context"
	"encoding/json"

	"github.com/OleksUMD/go-file-context/request"
	"github.com/OleksUMD/go-file-context/response"
	jrpc_server "github.com/OleksUMD/go-file-context/server"
)

func ParseGo(ctx context.Context, params json.RawMessage) (any, error) {
	select {
	case <-ctx.Done():
		return nil, nil
	default:
	}
	var req request.ParseFileRequest
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, jrpc_server.NewInvalidParamsError(err.Error())
	}
	resp, err := parseFile(req.FilePath)
	if err != nil {
		return nil, err
	}
	return &response.ParserResponse{FilePath: req.FilePath, Lines: resp}, nil
}
