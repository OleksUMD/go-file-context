package resolver

import (
	"context"
	"errors"

	"github.com/OleksUMD/go-file-context/types"
)

func ParseGo(ctx context.Context, req *types.ParseFileRequest) (*types.ParserResponse, error) {
	select {
	case <-ctx.Done():
		return nil, nil
	default:
	}
	resp, err := parseGoFile(req.FilePath)
	if err != nil {
		return nil, err
	}
	return &types.ParserResponse{FilePath: req.FilePath, Lines: resp}, nil
}

func ParsePy(ctx context.Context, req *types.ParseFileRequest) (*types.ParserResponse, error) {
	select {
	case <-ctx.Done():
		return nil, nil
	default:
	}
	return nil, errors.New("this method has not implemented yet")
}
