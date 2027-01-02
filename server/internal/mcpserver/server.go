package mcpserver

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// New returns a stateless Streamable HTTP MCP handler exposing the read-only Eventin tools.
func New(call Caller, opts Options) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{Name: "eventin", Version: opts.Version}, nil)
	registerReadTools(server, call, opts)
	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
}
