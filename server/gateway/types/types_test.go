package types

import (
	"encoding/json"
	"fmt"
	"testing"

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
	params := ParseFileRequest{FilePath: "/path/to/file.go"}
	jsonEncodedParams, jerr := json.Marshal(&params)
	assert.NoError(t, jerr)
	req := &Request{
		Method:  "Test.Method",
		ID:      &id,
		Params:  jsonEncodedParams,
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

func TestResponsesFuncs(t *testing.T) {
	id := "id"
	err := &Error{
		Code:    ErrorInvalidRequest,
		Message: "Test Error",
	}

	resp := NewErrorResponse(&id, err)
	assert.NotNil(t, resp)
	assert.NotNil(t, resp.Error)

	nerr := NewInvalidRequestError("Invalid request")
	assert.NotNil(t, nerr)
	assert.Equal(t, ErrorInvalidRequest, nerr.Code)

	succResp := NewSuccessResponse(&id, nil)
	assert.NotNil(t, succResp)
	assert.Nil(t, succResp.Error)
}

func TestNotificationRequest(t *testing.T) {
	req := &Request{}
	assert.True(t, req.IsNotification())
}
