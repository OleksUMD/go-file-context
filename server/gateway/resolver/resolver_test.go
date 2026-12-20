package resolver

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/OleksUMD/go-file-context/types"
	"github.com/stretchr/testify/assert"
)

func TestResolver(t *testing.T) {
	resolver := getResolver()
	assert.Equal(t, 2, len(resolver.handlers))

	ctx, cancel := context.WithCancel(context.Background())
	resp := resolver.Resolve(ctx, nil)
	assert.Nil(t, resp)

	cancel()
	resp = resolver.Resolve(ctx, &types.Request{})
	assert.Nil(t, resp)
}

func TestResolverCache(t *testing.T) {
	path := "/path/to/file.go"
	cachedResp := &types.ParserResponse{
		FilePath: path,
		Lines:    [][4]int{{1, 1, 1, 1}},
	}
	var id = "1"
	params := &types.ParseFileRequest{FilePath: "/path/to/file.go"}
	jsonEncodedParams, jerr := json.Marshal(params)
	assert.NoError(t, jerr)
	req := &types.Request{
		Method:  "Plugin.Parse.Go",
		ID:      &id,
		Params:  jsonEncodedParams,
		JSONRPC: "2.0",
	}
	resolver := getResolver()
	resolver.mu.Lock()
	resolver.cache[path] = cachedResp
	resolver.mu.Unlock()
	ctx := context.Background()
	res := resolver.Resolve(ctx, req)
	assert.NotNil(t, res)
	assert.Nil(t, res.Error)
	assert.Equal(t, id, *res.ID)
}

func TestResolverInvalidFile(t *testing.T) {
	path := "/path/to/file.txt"
	var id = "1"
	params := &types.ParseFileRequest{FilePath: path}
	jsonEncodedParams, jerr := json.Marshal(params)
	assert.NoError(t, jerr)
	req := &types.Request{
		Method:  "Plugin.Parse.Go",
		ID:      &id,
		Params:  jsonEncodedParams,
		JSONRPC: "2.0",
	}
	resolver := getResolver()
	ctx := context.Background()
	res := resolver.Resolve(ctx, req)
	assert.NotNil(t, res)
	assert.NotNil(t, res.Error)
	assert.Equal(t, id, *res.ID)
}

func TestResolverInValidRequest(t *testing.T) {
	var id = "1"
	params := &types.ParseFileRequest{FilePath: "/path/to/file.go"}
	jsonEncodedParams, jerr := json.Marshal(params)
	assert.NoError(t, jerr)
	reqWrongVersion := &types.Request{
		Method:  "Test.Method",
		ID:      &id,
		Params:  jsonEncodedParams,
		JSONRPC: "1.0",
	}
	reqWrongMethod := &types.Request{
		Method:  "Test.Method",
		ID:      &id,
		Params:  jsonEncodedParams,
		JSONRPC: "2.0",
	}

	resolver := getResolver()
	ctx := context.Background()
	res := resolver.Resolve(ctx, reqWrongVersion)
	assert.NotNil(t, res)
	assert.NotNil(t, res.Error)
	res = resolver.Resolve(ctx, reqWrongMethod)
	assert.NotNil(t, res)
	assert.NotNil(t, res.Error)
}

func TestResolverInvalidParams(t *testing.T) {
	var id = "1"
	params := &types.ParseFileRequest{}
	emptyParams, jerr := json.Marshal(params)
	assert.NoError(t, jerr)
	wrongType, jerr := json.Marshal(map[string]int{"filepath": 1, "refresh": 12})
	assert.NoError(t, jerr)
	reqEmpty := &types.Request{
		Method:  "Plugin.Parse.Go",
		ID:      &id,
		Params:  emptyParams,
		JSONRPC: "2.0",
	}
	reqWrong := &types.Request{
		Method:  "Plugin.Parse.Go",
		ID:      &id,
		Params:  wrongType,
		JSONRPC: "2.0",
	}
	resolver := getResolver()
	ctx := context.Background()
	res := resolver.Resolve(ctx, reqEmpty)
	assert.NotNil(t, res)
	assert.NotNil(t, res.Error)

	res = resolver.Resolve(ctx, reqWrong)
	assert.NotNil(t, res)
	assert.NotNil(t, res.Error)
}

func getResolver() *ParserResolver {
	logger := slog.New(&slog.JSONHandler{})
	return NewParserResolver(logger)
}
