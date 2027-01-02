package mcpserver

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const errCallerUnreachable = "Server tidak dapat dihubungi. Coba lagi."

type restDataEnvelope struct {
	Data     json.RawMessage `json:"data"`
	Metadata json.RawMessage `json:"metadata"`
}

type restErrorItem struct {
	Path     string   `json:"path"`
	Code     string   `json:"code"`
	Against  string   `json:"against"`
	Measured *float64 `json:"measured"`
	Required *float64 `json:"required"`
	Message  string   `json:"message"`
}

type restErrorEnvelope struct {
	Message    string          `json:"message"`
	Errors     []restErrorItem `json:"errors"`
	RetryAfter *int            `json:"retry_after,omitempty"`
}

func errorResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
	}
}

func extractData(status int, response []byte, callErr error) (json.RawMessage, *mcp.CallToolResult) {
	data, _, errRes := extractDataWithMetadata(status, response, callErr, "")
	return data, errRes
}

func extractDataForScope(status int, response []byte, callErr error, scope string) (json.RawMessage, *mcp.CallToolResult) {
	data, _, errRes := extractDataWithMetadata(status, response, callErr, scope)
	return data, errRes
}

func extractDataWithMetadata(status int, response []byte, callErr error, scope string) (json.RawMessage, json.RawMessage, *mcp.CallToolResult) {
	if callErr != nil {
		return nil, nil, errorResult(errCallerUnreachable)
	}
	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return nil, nil, errorResult(formatRESTError(status, response, scope))
	}
	var env restDataEnvelope
	if err := json.Unmarshal(response, &env); err != nil {
		return nil, nil, errorResult("Respons server tidak dapat dibaca.")
	}
	return env.Data, env.Metadata, nil
}

func formatRESTError(status int, response []byte, scope string) string {
	var env restErrorEnvelope
	_ = json.Unmarshal(response, &env)

	msg := normalizeErrorMessage(status, strings.TrimSpace(env.Message), env.RetryAfter, scope)

	var b strings.Builder
	fmt.Fprintf(&b, "%d: %s", status, msg)
	for _, item := range env.Errors {
		appendErrorItem(&b, item)
	}
	return b.String()
}

func normalizeErrorMessage(status int, msg string, retryAfter *int, scope string) string {
	switch status {
	case http.StatusUnauthorized:
		if msg == "" || strings.EqualFold(msg, "unauthorized") {
			return "Kunci API tidak valid, kedaluwarsa, atau dicabut."
		}
		return msg
	case http.StatusForbidden:
		if msg == "" || strings.EqualFold(msg, "forbidden") {
			return forbiddenMessage(scope)
		}
		return msg
	case http.StatusConflict:
		if strings.Contains(msg, "muat ulang") {
			return strings.ReplaceAll(msg, "muat ulang", "baca `get_storefront`")
		}
		return fallbackStatusMessage(status, msg)
	case http.StatusTooManyRequests:
		if msg == "" || strings.EqualFold(msg, "too many requests") {
			return rateLimitMessage(retryAfter)
		}
		return msg
	default:
		return fallbackStatusMessage(status, msg)
	}
}

func forbiddenMessage(scope string) string {
	if scope != "" {
		return fmt.Sprintf("Kunci ini tidak punya hak `%s`. Minta admin membuat kunci dengan hak itu.", scope)
	}
	return "Kunci ini tidak punya hak untuk aksi ini. Minta admin membuat kunci dengan hak yang sesuai."
}

func rateLimitMessage(retryAfter *int) string {
	if retryAfter != nil && *retryAfter > 0 {
		return fmt.Sprintf("Terlalu banyak permintaan. Coba lagi dalam %d detik.", *retryAfter)
	}
	return "Terlalu banyak permintaan. Coba lagi beberapa saat lagi."
}

func fallbackStatusMessage(status int, msg string) string {
	if msg != "" {
		return msg
	}
	if text := http.StatusText(status); text != "" {
		return text
	}
	return "Permintaan gagal."
}

func appendErrorItem(b *strings.Builder, item restErrorItem) {
	path := strings.TrimSpace(item.Path)
	msg := strings.TrimSpace(item.Message)
	detail := formatErrorDetail(item)
	if path == "" && msg == "" && detail == "" {
		return
	}
	b.WriteString("\n- ")
	if path != "" {
		b.WriteString(path)
		if msg != "" {
			b.WriteString(": ")
		}
	}
	b.WriteString(msg)
	b.WriteString(detail)
}

func formatErrorDetail(item restErrorItem) string {
	var parts []string
	if code := strings.TrimSpace(item.Code); code != "" {
		parts = append(parts, code)
	}
	if against := strings.TrimSpace(item.Against); against != "" {
		parts = append(parts, "terhadap "+against)
	}
	if item.Measured != nil {
		parts = append(parts, "terukur "+strconv.FormatFloat(*item.Measured, 'f', -1, 64))
	}
	if item.Required != nil {
		parts = append(parts, "minimal "+strconv.FormatFloat(*item.Required, 'f', -1, 64))
	}
	if len(parts) == 0 {
		return ""
	}
	return " [" + strings.Join(parts, ", ") + "]"
}

func isNullJSON(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}
