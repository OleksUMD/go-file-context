package resolver

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/OleksUMD/go-file-context/types"
)

type IResolver interface {
	Resolve(ctx context.Context, req *types.Request) *types.Response
}

type ParserResolver struct {
	handlers map[string]types.ParserHandler
	logger   *slog.Logger
	mu       sync.Mutex
	cache    map[string]*types.ParserResponse
}

func NewParserResolver(logger *slog.Logger) *ParserResolver {
	cache := make(map[string]*types.ParserResponse)
	handlers := make(map[string]types.ParserHandler)
	parserResolver := &ParserResolver{logger: logger, cache: cache, handlers: handlers}
	parserResolver.registerMethod("Plugin.Parse.Go", ParseGo)
	parserResolver.registerMethod("Plugin.Parse.Py", ParsePy)
	return parserResolver
}

func (pr *ParserResolver) registerMethod(method string, h types.ParserHandler) {
	pr.handlers[method] = h
}

func (pr *ParserResolver) Resolve(ctx context.Context, req *types.Request) (res *types.Response) {
	var err error
	if verr := req.Validate(); verr != nil {
		return types.NewErrorResponse(req.ID, verr)
	}

	handler, ok := pr.handlers[req.Method]
	if !ok {
		return types.NewErrorResponse(req.ID, types.NewMethodNotFoundError(req.Method))
	}
	var parserParams types.ParseFileRequest
	if err := json.Unmarshal(req.Params, &parserParams); err != nil {
		return types.NewErrorResponse(req.ID, types.NewInvalidParamsError(err.Error()))
	}

	if parserParams == (types.ParseFileRequest{}) {
		return types.NewErrorResponse(req.ID, types.NewInvalidParamsError("invalid or missed parameters"))
	}

	result, ok := pr.cache[parserParams.FilePath]
	if !ok || parserParams.Refresh {
		pr.logger.Error("OK is ", "ok", ok)
		pr.logger.Error("Refresh is ", "Refresh", parserParams.Refresh)
		result, err = handler(ctx, &parserParams)
	}
	if err != nil {
		res = types.NewErrorResponse(req.ID, types.ToRPCError(err))
	} else {

		res = types.NewSuccessResponse(req.ID, result)
	}
	pr.mu.Lock()
	defer pr.mu.Unlock()
	pr.cache[parserParams.FilePath] = result
	return
}
