package resolver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/OleksUMD/go-file-context/py"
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
	_, err := os.Stat(req.FilePath)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("python3", "-c", py.PythonScript, req.FilePath)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("python parser failed: %w", err)
	}

	var lines [][4]int
	if err := json.Unmarshal(out, &lines); err != nil {
		return nil, fmt.Errorf("failed to decode parser output: %w", err)
	}

	resp := types.ParserResponse{
		FilePath: req.FilePath,
		Lines:    lines,
	}
	return &resp, nil
}
