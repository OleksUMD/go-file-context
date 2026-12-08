package jrpc_server

import (
	"fmt"

	"github.com/OleksUMD/go-file-context/request"
	"github.com/OleksUMD/go-file-context/response"
)

type Request struct {
	JSONRPC string                    `json:"jsonrpc"`
	Method  string                    `json:"method"`
	Params  *request.ParseFileRequest `json:"params,omitempty"`
	ID      *string                   `json:"id,omitempty"`
}

type Response struct {
	JSONRPC string                   `json:"jsonrpc"`
	Result  *response.ParserResponse `json:"result,omitempty"`
	Error   *Error                   `json:"error,omitempty"`
	ID      *string                  `json:"id,omitempty"`
}

type Error struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Data    any    `json:"data,omitempty"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("Code: %d, Message: %s, Data: %v", e.Code, e.Message, e.Data)
}

func (r *Request) IsNotification() bool {
	return r.ID == nil
}

func (r *Request) Validate() *Error {
	if r.JSONRPC != "2.0" {
		return &Error{
			Code:    ErrorInvalidRequest,
			Message: "Invalid JSON-RPC version, must be 2.0",
		}
	}
	if r.Method == "" {
		return &Error{
			Code:    ErrorInvalidRequest,
			Message: "Method is required",
		}
	}
	if r.ID != nil && (r.Params == nil || *r.Params == (request.ParseFileRequest{})) {
		fmt.Println("Params is required")
		return &Error{
			Code:    ErrorInvalidRequest,
			Message: "Params is invalid or absent",
		}
	}

	return nil
}

func NewResponse(id *string, result *response.ParserResponse, err *Error) *Response {
	return &Response{
		JSONRPC: "2.0",
		Result:  result,
		Error:   err,
		ID:      id,
	}
}

func NewErrorResponse(id *string, err *Error) *Response {
	return NewResponse(id, nil, err)
}

func NewInvalidRequestError(msg string) *Error {
	return &Error{
		Code:    ErrorInvalidRequest,
		Message: msg,
	}
}

func NewSuccessResponse(id *string, result *response.ParserResponse) *Response {
	return NewResponse(id, result, nil)
}
