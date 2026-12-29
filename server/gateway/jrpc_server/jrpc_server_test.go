package jrpc_server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OleksUMD/go-file-context/logging"
	"github.com/OleksUMD/go-file-context/types"
	"github.com/OleksUMD/go-file-context/utils"
	"github.com/stretchr/testify/assert"
)

var tmpFileAbsPath string = getTestFilePath()

const fileDoesNotExist string = "/absolutely/unknown/file.go"

func TestJRPCSingleNotification(t *testing.T) {
	ctx := context.Background()
	// notification request
	sr := strings.NewReader("{\"jsonrpc\": \"2.0\", \"method\": \"Plugin.Parse.Go\"}\n")
	sw := bytes.Buffer{}
	err := runServer(ctx, sr, &sw)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(sw.Bytes()), "Notifcation request shouldn't have a response from the server")
}

func TestJRPCSingleRequest_Success(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	paramsReq := types.ParseFileRequest{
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
	paramsReq := types.ParseFileRequest{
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
	assert.Equal(t, types.ErrorInternal, resp.Error.Code)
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
	assert.Equal(t, types.ErrorInvalidJson, resp.Error.Code)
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
	assert.Equal(t, types.ErrorInvalidRequest, resp.Error.Code)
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
	assert.Equal(t, types.ErrorInvalidParams, resp.Error.Code)
	assert.Nil(t, resp.Result)
}

func TestJRPCSingleRequest_UnknownMethod(t *testing.T) {
	defer cleanupOnPanic()
	ctx := context.Background()
	paramsReq := types.ParseFileRequest{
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
	assert.Equal(t, types.ErrorMethodNotFound, resp.Error.Code)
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
	paramsReq := types.ParseFileRequest{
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
	assert.Equal(t, types.ErrorInvalidJson, resp.Error.Code)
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
	assert.Equal(t, types.ErrorInvalidRequest, respObj.Error.Code)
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
	assert.Equal(t, types.ErrorInvalidRequest, resp.Error.Code)
	assert.Nil(t, resp.Result)
}

func TestServerPrivateMethods(t *testing.T) {
	defer cleanupOnPanic()
	ctx, cancel := context.WithCancel(context.Background())
	sr := strings.NewReader("[]\n")
	sw := NewLimitedBuffer(2)
	serv := createServer(ctx, sr, sw)
	assert.NotNil(t, serv)
	resp := serv.encode(func() { return })
	assert.Nil(t, resp)
	rpcErr := &types.Error{
		Code:    types.ErrorInvalidRequest,
		Message: "Test",
	}
	convErr := types.ToRPCError(rpcErr)
	assert.ErrorIs(t, rpcErr, convErr)

	err := serv.send([]byte("Too long"))
	assert.NotNil(t, err)
	err = serv.conn.Send([]byte("Too long"))
	assert.NotNil(t, err)
	err = nil

	errData := serv.processBatch(ctx, []byte("test invalid string"))
	assert.NotNil(t, errData)
	var errResp types.Response
	err = json.Unmarshal(errData, &errResp)
	assert.Nil(t, err)
	assert.NotNil(t, errResp)
	assert.NotNil(t, errResp.Error)

	// should be the last one
	cancel()
	err = serv.serve(ctx)
	assert.NotNil(t, err)
}

func runServer(ctx context.Context, r io.Reader, w io.Writer) error {
	serv := createServer(ctx, r, w)
	return serv.Run(ctx)
}

func createServer(ctx context.Context, r io.Reader, w io.Writer) *Server {
	// logging.LogOutputDiscard
	logCfg := &logging.LoggerConfig{Output: logging.LogOutputDiscard}
	log := logging.NewLogger(logCfg)
	serv := NewServer(log, r, w, &JRPCServerOption{MaxInFlight: 4})
	return serv
}

func getTestFilePath() string {
	fileName := "test_jrpc_server_file.go"
	dir, err := utils.GetPluginRootDir()
	if err != nil {
		log.Fatal(err)
	}
	return filepath.Join(dir, fileName)
}

func decodeResponse(data []byte) (*types.Response, error) {
	var resp types.Response
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func decodeBatchResponse(data []byte) ([]types.Response, error) {
	var res []types.Response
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

type LimitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func NewLimitedBuffer(limit int) *LimitedBuffer {
	return &LimitedBuffer{
		buf:   *bytes.NewBuffer(make([]byte, 0, limit)),
		limit: limit,
	}
}

func (l *LimitedBuffer) Write(p []byte) (int, error) {
	if l.buf.Len()+len(p) > l.limit {
		return 0, errors.New("Limited buffer")
	}
	return l.buf.Write(p)
}
