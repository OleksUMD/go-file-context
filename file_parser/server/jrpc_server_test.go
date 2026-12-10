package jrpc_server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OleksUMD/go-file-context/logging"
	go_prsr "github.com/OleksUMD/go-file-context/parser"
	"github.com/OleksUMD/go-file-context/request"
	jrpc_server "github.com/OleksUMD/go-file-context/server"
	"github.com/OleksUMD/go-file-context/utils"
	"github.com/stretchr/testify/assert"
)

var tmpFileAbsPath string = getTestFilePath()

const fileDoesNotExist string = "/absolutely/unknown/file.go"

func TestJRPCSingleNotification(t *testing.T) {
	ctx := context.Background()
	// notification request
	sr := strings.NewReader("{\"jsonrpc\": \"2.0\", \"method\": \"notification\"}\n")
	sw := bytes.Buffer{}
	err := runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(sw.Bytes()), "Notifcation request shouldn't have a response from the server")
}

func TestJRPCSingleRequest_Success(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	paramsReq := request.ParseFileRequest{
		FilePath: tmpFileAbsPath,
	}
	paramJson, err := json.Marshal(&paramsReq)
	assert.NoError(t, err)
	id := "1"
	sr := strings.NewReader(
		fmt.Sprintf(
			"{\"jsonrpc\": \"2.0\", \"id\": \"%s\", \"method\": \"Plugin.Parse.Go\", \"params\": %s}\n",
			id,
			string(paramJson),
		),
	)
	sw := bytes.Buffer{}
	err = runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.Nil(t, resp.Error)
	assert.NotNil(t, resp.Result)
	assert.Equal(t, tmpFileAbsPath, resp.Result.FilePath)
	assert.Equal(t, id, *resp.ID)
	assert.NotZero(t, len(resp.Result.Lines))
}

func TestJRPCSingleRequest_FileDoesNotExist(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	paramsReq := request.ParseFileRequest{
		FilePath: fileDoesNotExist,
	}
	paramJson, err := json.Marshal(&paramsReq)
	assert.NoError(t, err)
	id := "1"
	sr := strings.NewReader(
		fmt.Sprintf(
			"{\"jsonrpc\": \"2.0\", \"id\": \"%s\", \"method\": \"Plugin.Parse.Go\", \"params\": %s}\n",
			id,
			string(paramJson),
		),
	)
	sw := bytes.Buffer{}
	err = runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.NotNil(t, resp.ID)
	assert.Equal(t, id, *resp.ID)
	assert.NotNil(t, resp.Error)
	assert.Equal(t, jrpc_server.ErrorInternal, resp.Error.Code)
	assert.Nil(t, resp.Result)
}

func TestJRPCSingleRequest_InvalidJson(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	sr := strings.NewReader(
		"{\"jsonrpc\": \"2.0\", \"id\": \"1\", \"test_field\": \"test_field_value\"]\n",
	)
	sw := bytes.Buffer{}
	err := runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.NotNil(t, resp.Error)
	assert.Nil(t, resp.ID)
	assert.Equal(t, jrpc_server.ErrorInvalidJson, resp.Error.Code)
	assert.Nil(t, resp.Result)
}

func TestJRPCSingleRequest_InvalidBody(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	sr := strings.NewReader(
		"{\"jsonrpc\": 2.0, \"id\": \"1\", \"test_field\": \"test_field_value\"}\n",
	)
	sw := bytes.Buffer{}
	err := runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.NotNil(t, resp.Error)
	assert.Equal(t, jrpc_server.ErrorInvalidRequest, resp.Error.Code)
	assert.Nil(t, resp.Result)
}

func TestJRPCSingleRequest_InvalidParams(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	paramJson, err := json.Marshal(&struct{ Test string }{Test: "test"})
	assert.NoError(t, err)
	sr := strings.NewReader(
		fmt.Sprintf("{\"jsonrpc\": \"2.0\", \"id\": \"1\", \"method\": \"Plugin.Parse.Go\", \"params\": %s}\n", string(paramJson)),
	)
	sw := bytes.Buffer{}
	err = runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.NotNil(t, resp.Error)
	assert.Equal(t, jrpc_server.ErrorInvalidRequest, resp.Error.Code)
	assert.Nil(t, resp.Result)
}

func TestJRPCSingleRequest_UnknownMethod(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	paramsReq := request.ParseFileRequest{
		FilePath: tmpFileAbsPath,
	}
	paramJson, err := json.Marshal(&paramsReq)
	assert.NoError(t, err)
	sr := strings.NewReader(
		fmt.Sprintf("{\"jsonrpc\": \"2.0\", \"id\": \"1\", \"method\": \"Method.Unknown\", \"params\": %s}\n", string(paramJson)),
	)
	sw := bytes.Buffer{}
	err = runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.NotNil(t, resp.Error)
	assert.Equal(t, jrpc_server.ErrorMethodNotFound, resp.Error.Code)
	assert.Nil(t, resp.Result)
}

func TestJRPCBatchNotification(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	// notification request
	sr := strings.NewReader("[{\"jsonrpc\": \"2.0\", \"method\": \"notification\"}]\n")
	sw := bytes.Buffer{}
	err := runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(sw.Bytes()), "Notifcation request shouldn't have a response from the server")
}

func TestJRPCBatchRequest_Success(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	paramsReq := request.ParseFileRequest{
		FilePath: tmpFileAbsPath,
	}
	paramJson, err := json.Marshal(&paramsReq)
	assert.NoError(t, err)
	sr := strings.NewReader(
		fmt.Sprintf("[{\"jsonrpc\": \"2.0\", \"id\": \"1\", \"method\": \"Plugin.Parse.Go\", \"params\": %s}]\n", string(paramJson)),
	)
	sw := bytes.Buffer{}
	err = runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeBatchResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, 1, len(resp))
	respObj := resp[0]
	assert.Nil(t, respObj.Error)
	assert.NotNil(t, respObj.Result)
	assert.Equal(t, tmpFileAbsPath, respObj.Result.FilePath)
	assert.Equal(t, "1", *respObj.ID)
	assert.NotZero(t, len(respObj.Result.Lines))
}

func TestJRPCBatchRequest_InvalidJson(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	sr := strings.NewReader(
		"[{\"jsonrpc\": \"2.0\", \"id\": \"1\", \"test_field\": \"test_field_value\"]\n",
	)
	sw := bytes.Buffer{}
	err := runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.NotNil(t, resp.Error)
	assert.Nil(t, resp.ID)
	assert.Equal(t, jrpc_server.ErrorInvalidJson, resp.Error.Code)
	assert.Nil(t, resp.Result)

}

func TestJRPCBatchRequest_InvalidBody(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	sr := strings.NewReader(
		"[{\"jsonrpc\": 2.0, \"id\": \"1\", \"test_field\": \"test_field_value\"}]\n",
	)
	sw := bytes.Buffer{}
	err := runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeBatchResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.Equal(t, 1, len(resp))
	respObj := resp[0]
	assert.NotNil(t, respObj.Error)
	assert.Nil(t, respObj.ID)
	assert.Equal(t, jrpc_server.ErrorInvalidRequest, respObj.Error.Code)
	assert.Nil(t, respObj.Result)
}

func TestJRPCBatchRequest_EmptyBatch(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	sr := strings.NewReader("[]\n")
	sw := bytes.Buffer{}
	err := runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	resp, err := decodeResponse(sw.Bytes())
	assert.NoError(t, err)
	assert.NotNil(t, resp.Error)
	assert.Nil(t, resp.ID)
	assert.Equal(t, jrpc_server.ErrorInvalidRequest, resp.Error.Code)
	assert.Nil(t, resp.Result)
}

func runServer(ctx context.Context, r io.Reader, w io.Writer) error {
	// io.Discard suppresses the logger output
	log := logging.NewLogger(io.Discard)
	serv := jrpc_server.NewServer(log, r, w, jrpc_server.JRPCServerOption{MaxInFlight: 4})
	serv.RegisterMethod("Plugin.Parse.Go", go_prsr.ParseGo)
	return serv.Run(ctx)
}

func getTestFilePath() string {
	fileName := "test_jrpc_server_file.go"
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	return filepath.Join(dir, fileName)
}

func decodeResponse(data []byte) (*jrpc_server.Response, error) {
	var resp jrpc_server.Response
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func decodeBatchResponse(data []byte) ([]jrpc_server.Response, error) {
	var res []jrpc_server.Response
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func cleanupOnPanic() {
	if p := recover(); p != nil {
		log.Printf("paniced %v", p)
		utils.CleanupPath(tmpFileAbsPath)
	}
}
