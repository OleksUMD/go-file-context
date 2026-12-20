package resolver

import (
	"context"
	"testing"

	"github.com/OleksUMD/go-file-context/types"
	"github.com/OleksUMD/go-file-context/utils"
	"github.com/stretchr/testify/assert"
)

func TestParseGoHandler_Success(t *testing.T) {
	path, err := utils.CreateValidGoFile("tmp_handler_testfile.go")
	assert.NoError(t, err)
	defer utils.CleanupPath(path)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := &types.ParseFileRequest{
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
	req := &types.ParseFileRequest{
		FilePath: path,
	}
	resp, err := ParseGo(ctx, req)
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func TestParseGoHandler_Failed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := &types.ParseFileRequest{
		FilePath: "/does/not/exist.go",
	}
	resp, err := ParseGo(ctx, req)
	assert.Nil(t, resp)
	assert.Error(t, err)
}

func TestParseGoHandler_ClosedCtx(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := &types.ParseFileRequest{
		FilePath: "/does/not/matter.go",
	}
	resp, err := ParseGo(ctx, req)
	assert.Nil(t, resp)
	assert.Nil(t, err)
}

func TestParsePyHandler_Success(t *testing.T) {
	path, err := utils.CreateValidPyFile("tmp_handler_testfile.py")
	assert.NoError(t, err)
	defer utils.CleanupPath(path)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := &types.ParseFileRequest{
		FilePath: path,
	}
	resp, err := ParsePy(ctx, req)
	assert.NoError(t, err)
	if resp == nil {
		t.Fatal("response should not be nil in this case")
	}
	assert.NotZero(t, resp.Lines)
}

func TestParsePyHandler_FailedInvalidFile(t *testing.T) {
	path, err := utils.CreateInValidGoFile("tmp_handler_invalid_testfile.py")
	assert.NoError(t, err)
	defer utils.CleanupPath(path)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := &types.ParseFileRequest{
		FilePath: path,
	}
	resp, err := ParsePy(ctx, req)
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func TestParsePyHandler_Failed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := &types.ParseFileRequest{
		FilePath: "/does/not/exist.py",
	}
	resp, err := ParsePy(ctx, req)
	assert.Nil(t, resp)
	assert.Error(t, err)
}

func TestParsePyHandler_ClosedCtx(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := &types.ParseFileRequest{
		FilePath: "/does/not/matter.py",
	}
	resp, err := ParsePy(ctx, req)
	assert.Nil(t, resp)
	assert.Nil(t, err)
}
