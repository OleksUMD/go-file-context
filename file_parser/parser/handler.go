package go_parser

import (
	"context"

	"github.com/OleksUMD/go-file-context/request"
	"github.com/OleksUMD/go-file-context/response"
)

func ParseGo(_ context.Context, args *request.ParseFileRequest) (*response.ParserResponse, error) {
	resp, err := parseFile(args.FilePath)
	if err != nil {
		return nil, err
	}
	return &response.ParserResponse{FilePath: args.FilePath, Lines: resp}, nil
}
