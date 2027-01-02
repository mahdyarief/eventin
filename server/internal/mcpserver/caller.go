package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Caller runs one REST request as the holder of key and returns the raw response.
type Caller interface {
	Call(ctx context.Context, key, method, path string, body any) (status int, response []byte, err error)
}

// Options configures the MCP HTTP handler.
type Options struct {
	Version    string // application version sent as Implementation.Version
	PublicURL  string // site origin without trailing slash, used for url fields
	Storefront bool   // when true, registers stage-1 storefront and identity tools
}

func apiKeyFromRequest(req *mcp.CallToolRequest) string {
	if req == nil || req.Extra == nil || req.Extra.Header == nil {
		return ""
	}
	return req.Extra.Header.Get("X-API-Key")
}
