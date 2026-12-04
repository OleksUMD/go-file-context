package go_parser

import (
	"encoding/json"

	"github.com/OleksUMD/go-file-context/request"
	"github.com/OleksUMD/go-file-context/response"
)

func ParseGo(params json.RawMessage) (any, error) {
	var req request.ParseFileRequest
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, err
	}
	resp, err := parseFile(req.FilePath)
	if err != nil {
		return nil, err
	}
	return &response.ParserResponse{FilePath: req.FilePath, Lines: resp}, nil
}
