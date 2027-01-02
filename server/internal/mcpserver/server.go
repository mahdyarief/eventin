package mcpserver

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// New returns a stateless Streamable HTTP MCP handler exposing Eventin tools.
// Stage-1 storefront tools are registered only when opts.Storefront is true.
func New(call Caller, opts Options) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "eventin", Version: opts.Version}, nil)
	registerReadTools(server, call, opts)
	if opts.Storefront {
		registerStorefrontTools(server, call)
		registerPublishTools(server, call, opts)
		registerTransferTools(server, call)
		registerIdentityTools(server, call)
		registerEventTools(server, call, opts)
	}
	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
}
