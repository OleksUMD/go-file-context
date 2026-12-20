package types

import (
	"context"
	"encoding/json"
)

type NotificationHandler func(ctx context.Context, params json.RawMessage) error

type ParserHandler func(ctx context.Context, params *ParseFileRequest) (*ParserResponse, error)
