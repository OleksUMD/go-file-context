package jrpc_server

import (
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
