package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// FileUpload is a request body sent as the multipart "file" part instead of JSON.
type FileUpload []byte

// Caller runs one REST request as the holder of key and returns the raw response.
type Caller interface {
	Call(ctx context.Context, key, method, path string, body any) (status int, response []byte, err error)
}

// retryAfterCaller is an optional Caller extension that forwards the
// Retry-After response header so stage-1 429 tool errors report wait seconds.
type retryAfterCaller interface {
	CallWithRetryAfter(ctx context.Context, key, method, path string, body any) (status int, response []byte, retryAfter string, err error)
}

func callREST(ctx context.Context, call Caller, key, method, path string, body any) (int, []byte, string, error) {
	if rc, ok := call.(retryAfterCaller); ok {
		return rc.CallWithRetryAfter(ctx, key, method, path, body)
	}
	status, resp, err := call.Call(ctx, key, method, path, body)
	return status, resp, "", err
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
