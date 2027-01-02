package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	defaultRevisionsLimit = 20
	maxRevisionsLimit     = 50
)

var (
	previewStorefrontInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"revision"},
		"properties": map[string]any{
			"revision": map[string]any{
				"type":        "integer",
				"minimum":     0,
				"description": "Nomor revisi storefront yang ingin dipratinjau.",
			},
		},
	})

	listRevisionsInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"properties": map[string]any{
			"limit": map[string]any{
				"type":        "integer",
				"minimum":     1,
				"maximum":     maxRevisionsLimit,
				"default":     defaultRevisionsLimit,
				"description": "Jumlah maksimum revisi yang dikembalikan (1-50, bawaan 20).",
			},
			"before": map[string]any{
				"type":        "integer",
				"minimum":     1,
				"description": "Ambil revisi dengan nomor lebih kecil dari nilai ini.",
			},
		},
	})

	publishStorefrontInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"revision"},
		"properties": map[string]any{
			"revision": map[string]any{
				"type":        "integer",
				"minimum":     1,
				"description": "Nomor revisi draf yang akan diterbitkan.",
			},
		},
	})

	rollbackStorefrontInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"revision", "expected_live_revision"},
		"properties": map[string]any{
			"revision": map[string]any{
				"type":        "integer",
				"minimum":     0,
				"description": "Nomor revisi tujuan (0 untuk kembali ke tampilan bawaan).",
			},
			"expected_live_revision": map[string]any{
				"type":        "integer",
				"minimum":     0,
				"description": "Nomor live_revision saat ini dari get_storefront.",
			},
		},
	})
)

type previewStorefrontInput struct {
	Revision int `json:"revision"`
}

type listRevisionsInput struct {
	Limit  *int `json:"limit,omitempty"`
	Before *int `json:"before,omitempty"`
}

type publishStorefrontInput struct {
	Revision int `json:"revision"`
}

type rollbackStorefrontInput struct {
	Revision             int `json:"revision"`
	ExpectedLiveRevision int `json:"expected_live_revision"`
}

// PreviewStorefrontOutput matches the preview_storefront tool contract.
type PreviewStorefrontOutput struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expires_at"`
}

// StorefrontRevisionItem matches one item from GET /api/v1/storefront/revisions.
type StorefrontRevisionItem struct {
	Number        int               `json:"number"`
	SchemaVersion int               `json:"schema_version"`
	Note          string            `json:"note"`
	State         string            `json:"state"`
	RestoredFrom  *int              `json:"restored_from"`
	CreatedByName string            `json:"created_by_name"`
	APIKeyName    string            `json:"api_key_name"`
	CreatedAt     string            `json:"created_at"`
	PublishedAt   *string           `json:"published_at"`
	Swatches      map[string]string `json:"swatches"`
}

// ListStorefrontRevisionsOutput matches the list_storefront_revisions tool contract.
type ListStorefrontRevisionsOutput struct {
	Revisions  []StorefrontRevisionItem `json:"revisions"`
	NextBefore *int                     `json:"next_before"`
}

// PublishStorefrontOutput matches the publish_storefront tool contract.
type PublishStorefrontOutput struct {
	LiveRevision     int    `json:"live_revision"`
	PreviousRevision int    `json:"previous_revision"`
	URL              string `json:"url"`
}

// RollbackStorefrontOutput matches the rollback_storefront tool contract.
type RollbackStorefrontOutput struct {
	LiveRevision int `json:"live_revision"`
	RestoredFrom int `json:"restored_from"`
}

type publishTools struct {
	call      Caller
	publicURL string
}

func registerPublishTools(server *mcp.Server, call Caller, opts Options) {
	pt := &publishTools{
		call:      call,
		publicURL: strings.TrimRight(opts.PublicURL, "/"),
	}
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true}
	nonDestructive := &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(false)}
	destructive := &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true)}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "preview_storefront",
		Description: "Buat tautan pratinjau sementara untuk satu revisi storefront.",
		InputSchema: previewStorefrontInputSchema,
		Annotations: nonDestructive,
	}, pt.previewStorefront)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_storefront_revisions",
		Description: "Daftar riwayat revisi tampilan beserta status dan ringkasan palet warnanya.",
		InputSchema: listRevisionsInputSchema,
		Annotations: readOnly,
	}, pt.listRevisions)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "publish_storefront",
		Description: "Terbitkan revisi draf tampilan saat ini ke halaman publik. Langsung terlihat pengunjung.",
		InputSchema: publishStorefrontInputSchema,
		Annotations: destructive,
	}, pt.publishStorefront)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "rollback_storefront",
		Description: "Pulihkan tampilan ke revisi lama (0 = bawaan) dan buang draf aktif. Langsung terlihat pengunjung.",
		InputSchema: rollbackStorefrontInputSchema,
		Annotations: destructive,
	}, pt.rollbackStorefront)
}

func (pt *publishTools) previewStorefront(ctx context.Context, req *mcp.CallToolRequest, in previewStorefrontInput) (*mcp.CallToolResult, PreviewStorefrontOutput, error) {
	if in.Revision < 0 {
		return errorResult("revision tidak boleh negatif."), PreviewStorefrontOutput{}, nil
	}
	path := "/api/v1/storefront/revisions/" + strconv.Itoa(in.Revision) + "/preview"
	status, resp, retryAfter, err := callREST(ctx, pt.call, apiKeyFromRequest(req), http.MethodPost, path, nil)
	data, errRes := extractDataForScope(status, resp, retryAfter, err, scopeStorefrontEdit)
	if errRes != nil {
		return errRes, PreviewStorefrontOutput{}, nil
	}
	if isNullJSON(data) {
		return errorResult("Respons pratinjau tampilan tidak dapat dibaca."), PreviewStorefrontOutput{}, nil
	}
	var out PreviewStorefrontOutput
	if err := json.Unmarshal(data, &out); err != nil {
		return errorResult("Respons pratinjau tampilan tidak dapat dibaca."), PreviewStorefrontOutput{}, nil
	}
	return nil, out, nil
}

func (pt *publishTools) listRevisions(ctx context.Context, req *mcp.CallToolRequest, in listRevisionsInput) (*mcp.CallToolResult, ListStorefrontRevisionsOutput, error) {
	path, errMsg := buildListRevisionsPath(in)
	if errMsg != "" {
		return errorResult(errMsg), ListStorefrontRevisionsOutput{}, nil
	}
	status, resp, retryAfter, err := callREST(ctx, pt.call, apiKeyFromRequest(req), http.MethodGet, path, nil)
	data, metaRaw, errRes := extractDataWithMetadata(status, resp, retryAfter, err, scopeStorefrontEdit)
	if errRes != nil {
		return errRes, ListStorefrontRevisionsOutput{}, nil
	}
	var items []StorefrontRevisionItem
	if err := json.Unmarshal(data, &items); err != nil {
		return errorResult("Respons daftar revisi tidak dapat dibaca."), ListStorefrontRevisionsOutput{}, nil
	}
	if items == nil {
		items = []StorefrontRevisionItem{}
	}
	var meta struct {
		NextBefore *int `json:"next_before"`
	}
	if !isNullJSON(metaRaw) {
		_ = json.Unmarshal(metaRaw, &meta)
	}
	return nil, ListStorefrontRevisionsOutput{Revisions: items, NextBefore: meta.NextBefore}, nil
}

func (pt *publishTools) publishStorefront(ctx context.Context, req *mcp.CallToolRequest, in publishStorefrontInput) (*mcp.CallToolResult, PublishStorefrontOutput, error) {
	if in.Revision < 1 {
		return errorResult("revision harus bernilai >= 1."), PublishStorefrontOutput{}, nil
	}
	key := apiKeyFromRequest(req)
	liveView, errRes := fetchStorefrontView(ctx, pt.call, key, http.MethodGet, "/api/v1/storefront?revision=live", nil, scopeStorefrontEdit)
	if errRes != nil {
		return errRes, PublishStorefrontOutput{}, nil
	}
	body := map[string]int{"revision": in.Revision}
	pubView, errRes := fetchStorefrontView(ctx, pt.call, key, http.MethodPost, "/api/v1/storefront/publish", body, scopeStorefrontPublish)
	if errRes != nil {
		return errRes, PublishStorefrontOutput{}, nil
	}
	return nil, PublishStorefrontOutput{
		LiveRevision:     pubView.LiveRevision,
		PreviousRevision: liveView.LiveRevision,
		URL:              pt.publicURL + "/",
	}, nil
}

func (pt *publishTools) rollbackStorefront(ctx context.Context, req *mcp.CallToolRequest, in rollbackStorefrontInput) (*mcp.CallToolResult, RollbackStorefrontOutput, error) {
	if in.Revision < 0 {
		return errorResult("revision tidak boleh negatif."), RollbackStorefrontOutput{}, nil
	}
	if in.ExpectedLiveRevision < 0 {
		return errorResult("expected_live_revision tidak boleh negatif."), RollbackStorefrontOutput{}, nil
	}
	body := map[string]int{
		"revision":               in.Revision,
		"expected_live_revision": in.ExpectedLiveRevision,
	}
	view, errRes := fetchStorefrontView(ctx, pt.call, apiKeyFromRequest(req), http.MethodPost, "/api/v1/storefront/rollback", body, scopeStorefrontPublish)
	if errRes != nil {
		return errRes, RollbackStorefrontOutput{}, nil
	}
	return nil, RollbackStorefrontOutput{
		LiveRevision: view.LiveRevision,
		RestoredFrom: in.Revision,
	}, nil
}

func buildListRevisionsPath(in listRevisionsInput) (string, string) {
	limit := defaultRevisionsLimit
	if in.Limit != nil {
		limit = *in.Limit
	}
	if limit < 1 || limit > maxRevisionsLimit {
		return "", "limit harus bernilai antara 1 dan 50."
	}
	path := "/api/v1/storefront/revisions?limit=" + strconv.Itoa(limit)
	if in.Before == nil {
		return path, ""
	}
	if *in.Before < 1 {
		return "", "before harus bernilai >= 1."
	}
	return path + "&before=" + strconv.Itoa(*in.Before), ""
}
