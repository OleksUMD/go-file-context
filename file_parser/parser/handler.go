package go_parser

import (
	"context"

	"github.com/OleksUMD/go-file-context/request"
	"github.com/OleksUMD/go-file-context/response"
)

func ParseGo(ctx context.Context, req *request.ParseFileRequest) (*response.ParserResponse, error) {
	select {
	case <-ctx.Done():
		return nil, nil
	default:
	}
	resp, err := parseFile(req.FilePath)
	if err != nil {
		return nil, err
	}
	return &response.ParserResponse{FilePath: req.FilePath, Lines: resp}, nil
}
