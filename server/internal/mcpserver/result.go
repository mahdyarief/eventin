package mcpserver

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const errCallerUnreachable = "Server tidak dapat dihubungi. Coba lagi."

type restDataEnvelope struct {
	Data json.RawMessage `json:"data"`
}

type restErrorItem struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

type restErrorEnvelope struct {
	Message string          `json:"message"`
	Errors  []restErrorItem `json:"errors"`
}

func errorResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
	}
}

func extractData(status int, response []byte, callErr error) (json.RawMessage, *mcp.CallToolResult) {
	if callErr != nil {
		return nil, errorResult(errCallerUnreachable)
	}
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, errorResult(formatRESTError(status, response))
	}
	var env restDataEnvelope
	if err := json.Unmarshal(response, &env); err != nil {
		return nil, errorResult("Respons server tidak dapat dibaca.")
	}
	return env.Data, nil
}

func formatRESTError(status int, response []byte) string {
	var env restErrorEnvelope
	_ = json.Unmarshal(response, &env)

	msg := strings.TrimSpace(env.Message)
	if msg == "" {
		msg = http.StatusText(status)
	}
	if msg == "" {
		msg = "Permintaan gagal."
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%d: %s", status, msg)
	for _, item := range env.Errors {
		appendErrorItem(&b, item)
	}
	return b.String()
}

func appendErrorItem(b *strings.Builder, item restErrorItem) {
	path := strings.TrimSpace(item.Path)
	msg := strings.TrimSpace(item.Message)
	if path == "" && msg == "" {
		return
	}
	b.WriteString("\n- ")
	if path == "" {
		b.WriteString(msg)
		return
	}
	b.WriteString(path)
	if msg != "" {
		b.WriteString(": ")
		b.WriteString(msg)
	}
}

func isNullJSON(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}
