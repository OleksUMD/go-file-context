package types

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewError(t *testing.T) {
	message := "Test Error Message"
	data := map[string]string{"data": "test data"}
	err := NewError(ErrorInvalidRequest, message, data)
	assert.Equal(t, ErrorInvalidRequest, err.Code)
	assert.Equal(t, message, err.Message)
	assert.Equal(t, data, err.Data)
}

func TestNewParseError(t *testing.T) {
	data := map[string]string{"data": "test data"}
	err := NewParseError(data)
	assert.Equal(t, ErrorParseError, err.Code)
	assert.Equal(t, "Parse error", err.Message)
	assert.Equal(t, data, err.Data)
}

func TestNewMethodNotFoundError(t *testing.T) {
	method := "method"
	err := NewMethodNotFoundError(method)
	assert.Equal(t, ErrorMethodNotFound, err.Code)
	assert.Equal(t, "Method not found: "+method, err.Message)
	assert.Nil(t, err.Data)
}

func TestNewInvalidParamsError(t *testing.T) {
	message := "Invalid params"
	err := NewInvalidParamsError(message)
	assert.Equal(t, ErrorInvalidParams, err.Code)
	assert.Equal(t, message, err.Message)
	assert.Nil(t, err.Data)
}

func TestNewInvalidJsonError(t *testing.T) {
	message := "Invalid JSON"
	err := NewInvalidJsonError(message)
	assert.Equal(t, ErrorInvalidJson, err.Code)
	assert.Equal(t, message, err.Message)
	assert.Nil(t, err.Data)
}

func TestNewInternalError(t *testing.T) {
	errMessage := "Internal Error"
	err := errors.New(errMessage)
	servErr := NewInternalError(err)
	assert.Equal(t, ErrorInternal, servErr.Code)
	assert.Equal(t, "Internal error", servErr.Message)
	assert.Equal(t, err.Error(), servErr.Data)
}

func TestToRPCError(t *testing.T) {
	var expErr *Error
	errMessage := "Parse Error"
	err := errors.New(errMessage)
	servErr := NewParseError(err)
	convErr := ToRPCError(err)
	convServErr := ToRPCError(servErr)
	assert.ErrorAs(t, convErr, &expErr)
	assert.ErrorAs(t, convServErr, &expErr)
}
