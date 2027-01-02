package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var updateSiteIdentityInputSchema = mustMarshalSchema(map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"minProperties":        1,
	"properties": map[string]any{
		"app_name": map[string]any{
			"type":        "string",
			"minLength":   1,
			"maxLength":   60,
			"description": "Nama aplikasi (wajib jika identitas belum pernah diatur).",
		},
		"name": map[string]any{
			"type":        "string",
			"minLength":   1,
			"maxLength":   120,
			"description": "Nama penyelenggara (wajib jika identitas belum pernah diatur).",
		},
		"description": map[string]any{
			"type":        "string",
			"maxLength":   500,
			"description": "Deskripsi singkat penyelenggara.",
		},
		"contact": map[string]any{
			"type":        "string",
			"maxLength":   250,
			"description": "Kontak penyelenggara.",
		},
	},
})

type identityTools struct {
	call Caller
}

func registerIdentityTools(server *mcp.Server, call Caller) {
	it := &identityTools{call: call}
	destructive := &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: boolPtr(true)}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_site_identity",
		Description: "Ubah identitas situs penyelenggara (hanya kolom yang berubah). Nama ini juga dipakai di email, langsung tayang, dan tidak ikut rollback.",
		InputSchema: updateSiteIdentityInputSchema,
		Annotations: destructive,
	}, it.updateSiteIdentity)
	registerIdentityImageTools(server, it, destructive)
}

func (it *identityTools) updateSiteIdentity(ctx context.Context, req *mcp.CallToolRequest, in map[string]json.RawMessage) (*mcp.CallToolResult, SiteIdentityOutput, error) {
	patch, errMsg := parseIdentityPatch(in)
	if errMsg != "" {
		return errorResult(errMsg), SiteIdentityOutput{}, nil
	}

	key := apiKeyFromRequest(req)
	status, resp, retryAfter, err := callREST(ctx, it.call, key, http.MethodGet, "/api/v1/organizer", nil)
	data, errRes := extractDataForScope(status, resp, retryAfter, err, scopeStorefrontPublish)
	if errRes != nil {
		return errRes, SiteIdentityOutput{}, nil
	}

	exists := !isNullJSON(data)
	var merged SiteIdentityOutput
	if exists {
		if err := json.Unmarshal(data, &merged); err != nil {
			return errorResult("Respons identitas situs tidak dapat dibaca."), SiteIdentityOutput{}, nil
		}
	}
	applyIdentityPatch(&merged, patch)
	if !exists && (strings.TrimSpace(merged.AppName) == "" || strings.TrimSpace(merged.Name) == "") {
		return errorResult("Identitas situs belum diatur; app_name dan name wajib diisi."), SiteIdentityOutput{}, nil
	}

	putStatus, putResp, putRetryAfter, putErr := callREST(ctx, it.call, key, http.MethodPut, "/api/v1/organizer", merged.SiteIdentityText)
	putData, errRes := extractDataForScope(putStatus, putResp, putRetryAfter, putErr, scopeStorefrontPublish)
	if errRes != nil {
		return errRes, SiteIdentityOutput{}, nil
	}
	if isNullJSON(putData) {
		return nil, merged, nil
	}
	var out SiteIdentityOutput
	if err := json.Unmarshal(putData, &out); err != nil {
		return errorResult("Respons identitas situs tidak dapat dibaca."), SiteIdentityOutput{}, nil
	}
	return nil, out, nil
}

func parseIdentityPatch(in map[string]json.RawMessage) (map[string]string, string) {
	if len(in) == 0 {
		return nil, "Minimal satu kolom identitas harus diisi."
	}
	patch := make(map[string]string, len(in))
	for field, raw := range in {
		if !isIdentityField(field) {
			return nil, "Kolom identitas tidak dikenal: " + field + "."
		}
		if isNullJSON(raw) {
			return nil, field + " tidak boleh null."
		}
		var val string
		if err := json.Unmarshal(raw, &val); err != nil {
			return nil, field + " harus berupa teks."
		}
		patch[field] = val
	}
	return patch, ""
}

func applyIdentityPatch(dst *SiteIdentityOutput, patch map[string]string) {
	for field, val := range patch {
		switch field {
		case "app_name":
			dst.AppName = val
		case "name":
			dst.Name = val
		case "description":
			dst.Description = val
		case "contact":
			dst.Contact = val
		}
	}
}

func isIdentityField(name string) bool {
	switch name {
	case "app_name", "name", "description", "contact":
		return true
	default:
		return false
	}
}
