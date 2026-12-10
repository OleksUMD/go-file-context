package go_parser

import (
	"context"
	"testing"

	"github.com/OleksUMD/go-file-context/request"
	"github.com/OleksUMD/go-file-context/utils"
	"github.com/stretchr/testify/assert"
)

func TestParseGoHandler_Success(t *testing.T) {
	path, err := utils.CreateValidGoFile("tmp_handler_testfile.go")
	assert.NoError(t, err)
	defer utils.CleanupPath(path)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := &request.ParseFileRequest{
		FilePath: path,
	}
	resp, err := ParseGo(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotZero(t, resp.Lines)
}

func TestParseGoHandler_FailedInvalidFile(t *testing.T) {
	path, err := utils.CreateInValidGoFile("tmp_handler_invalid_testfile.go")
	assert.NoError(t, err)
	defer utils.CleanupPath(path)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := &request.ParseFileRequest{
		FilePath: path,
	}
	resp, err := ParseGo(ctx, req)
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func TestParseGoHandler_Failed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := &request.ParseFileRequest{
		FilePath: "/does/not/exist.go",
	}
	resp, err := ParseGo(ctx, req)
	assert.Nil(t, resp)
	assert.Error(t, err)
}

func TestParseGoHandler_ClosedCtx(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := &request.ParseFileRequest{
		FilePath: "/does/not/matter.go",
	}
	resp, err := ParseGo(ctx, req)
	assert.Nil(t, resp)
	assert.Nil(t, err)
}
