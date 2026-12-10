package jrpc_server

import (
	"fmt"
	"testing"

	"github.com/OleksUMD/go-file-context/request"
	"github.com/stretchr/testify/assert"
)

func TestError(t *testing.T) {
	err := Error{
		Message: "Test Error",
		Code:    ErrorInternal,
		Data:    "Some Any Data",
	}
	expecErrStr := fmt.Sprintf("Code: %d, Message: %s, Data: %v", err.Code, err.Message, err.Data)
	assert.Equal(t, expecErrStr, err.Error())
}

func TestValidateRequest(t *testing.T) {
	var id = "1"
	var err *Error
	req := &Request{
		Method:  "Test.Method",
		ID:      &id,
		Params:  &request.ParseFileRequest{FilePath: "/path/to/file.go"},
		JSONRPC: "2.0",
	}
	err = req.Validate()
	assert.Nil(t, err)

	req.JSONRPC = "1.0"
	err = req.Validate()
	assert.NotNil(t, err)
	assert.Equal(t, ErrorInvalidRequest, err.Code)
	assert.Equal(t, "Invalid JSON-RPC version, must be 2.0", err.Message)
	req.JSONRPC = "2.0"

	req.Method = ""
	err = req.Validate()
	assert.NotNil(t, err)
	assert.Equal(t, ErrorInvalidRequest, err.Code)
	assert.Equal(t, "Method is required", err.Message)
	req.Method = "Test.Method"

	req.Params = nil
	err = req.Validate()
	assert.NotNil(t, err)
	assert.Equal(t, ErrorInvalidRequest, err.Code)
	assert.Equal(t, "Params is invalid or absent", err.Message)
}
