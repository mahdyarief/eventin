package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/lib/storefront"
)

const importSEOReminder = "Periksa judul dan deskripsi SEO; dokumen mungkin menyebut penyelenggara lain."

var (
	exportStorefrontInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties":           map[string]any{"revision": revisionParamSchema},
	})

	importStorefrontInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"expected_revision", "document"},
		"properties": map[string]any{
			"expected_revision": map[string]any{
				"type":        "integer",
				"minimum":     0,
				"description": "Nilai head_revision terbaru dari get_storefront (0 jika masih bawaan).",
			},
			"document": map[string]any{
				"type":        "object",
				"description": "Dokumen ekspor storefront berformat eventin.storefront.",
			},
		},
	})
)

type importStorefrontInput struct {
	ExpectedRevision int            `json:"expected_revision"`
	Document         map[string]any `json:"document"`
}

// ImportStorefrontOutput matches the import_storefront tool contract.
type ImportStorefrontOutput struct {
	DraftRevision int                   `json:"draft_revision"`
	Contrast      []storefront.Contrast `json:"contrast"`
	Reminders     []string              `json:"reminders"`
}

type transferTools struct {
	call Caller
}

func registerTransferTools(server *mcp.Server, call Caller) {
	tt := &transferTools{call: call}
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}
	nonDestructive := &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false)}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "export_storefront",
		Description: "Ekspor konfigurasi tampilan sebagai dokumen portabel eventin.storefront.",
		InputSchema: exportStorefrontInputSchema,
		Annotations: readOnly,
	}, tt.exportStorefront)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "import_storefront",
		Description: "Impor dokumen ekspor eventin.storefront ke draf baru. Tinjau ulang SEO setelah impor.",
		InputSchema: importStorefrontInputSchema,
		Annotations: nonDestructive,
	}, tt.importStorefront)
}

func (tt *transferTools) exportStorefront(ctx context.Context, req *mcp.CallToolRequest, in map[string]json.RawMessage) (*mcp.CallToolResult, storefront.Document, error) {
	rev, errMsg := parseRevisionParam(in)
	if errMsg != "" {
		return errorResult(errMsg), storefront.Document{}, nil
	}
	path := "/api/v1/storefront/export?revision=" + rev
	status, resp, retryAfter, err := callREST(ctx, tt.call, apiKeyFromRequest(req), http.MethodGet, path, nil)
	data, errRes := extractDataForScope(status, resp, retryAfter, err, scopeStorefrontEdit)
	if errRes != nil {
		return errRes, storefront.Document{}, nil
	}
	if isNullJSON(data) {
		return errorResult("Respons dokumen ekspor tidak dapat dibaca."), storefront.Document{}, nil
	}
	var doc storefront.Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return errorResult("Respons dokumen ekspor tidak dapat dibaca."), storefront.Document{}, nil
	}
	return nil, doc, nil
}

func (tt *transferTools) importStorefront(ctx context.Context, req *mcp.CallToolRequest, in importStorefrontInput) (*mcp.CallToolResult, ImportStorefrontOutput, error) {
	if in.ExpectedRevision < 0 {
		return errorResult("expected_revision tidak boleh negatif."), ImportStorefrontOutput{}, nil
	}
	if len(in.Document) == 0 {
		return errorResult("document wajib berupa objek dokumen ekspor."), ImportStorefrontOutput{}, nil
	}
	body := map[string]any{
		"expected_revision": in.ExpectedRevision,
		"document":          in.Document,
	}
	view, errRes := fetchStorefrontView(ctx, tt.call, apiKeyFromRequest(req), http.MethodPost, "/api/v1/storefront/import", body, scopeStorefrontEdit)
	if errRes != nil {
		return errRes, ImportStorefrontOutput{}, nil
	}
	if view.DraftRevision == nil {
		return errorResult("Respons impor tampilan tidak memuat draft_revision."), ImportStorefrontOutput{}, nil
	}
	reminders := []string{}
	if hasSEOContent(view.Config.SEO) {
		reminders = append(reminders, importSEOReminder)
	}
	return nil, ImportStorefrontOutput{
		DraftRevision: *view.DraftRevision,
		Contrast:      view.Contrast,
		Reminders:     reminders,
	}, nil
}

func hasSEOContent(seo storefront.SEO) bool {
	return strings.TrimSpace(seo.Title) != "" || strings.TrimSpace(seo.Description) != ""
}
