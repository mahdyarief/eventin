package mcpserver

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/lib/siteimage"
	"eventin/internal/models"
)

var siteImageKindSchema = map[string]any{
	"type":        "string",
	"enum":        []string{string(models.OrganizerLogo), string(models.OrganizerIcon)},
	"description": "logo: kepala situs, halaman masuk dan panel admin. icon: ikon tab dan layar utama ponsel; bila kosong diturunkan dari logo.",
}

var uploadSiteImageInputSchema = mustMarshalSchema(map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []string{"kind", "image_base64"},
	"properties": map[string]any{
		"kind": siteImageKindSchema,
		"image_base64": map[string]any{
			"type":        "string",
			"minLength":   1,
			"maxLength":   base64.StdEncoding.EncodedLen(siteimage.MaxBytes),
			"description": "Isi berkas PNG, JPG atau WebP (maks. 2 MB, sisi 32–3000 piksel) dalam base64 standar, tanpa awalan data:.",
		},
	},
})

var deleteSiteImageInputSchema = mustMarshalSchema(map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []string{"kind"},
	"properties":           map[string]any{"kind": siteImageKindSchema},
})

type uploadSiteImageInput struct {
	Kind        string `json:"kind"`
	ImageBase64 string `json:"image_base64"`
}

type deleteSiteImageInput struct {
	Kind string `json:"kind"`
}

func registerIdentityImageTools(server *mcp.Server, it *identityTools, annotations *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "upload_site_image",
		Description: "Pasang atau ganti logo atau ikon situs. Langsung tayang dan tidak ikut rollback. Untuk berkas besar, kirim multipart ke POST /api/v1/organizer/logo atau /icon dengan kunci API yang sama.",
		InputSchema: uploadSiteImageInputSchema,
		Annotations: annotations,
	}, it.uploadSiteImage)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_site_image",
		Description: "Hapus logo atau ikon situs sehingga tampilan bawaan dipakai lagi. Langsung tayang dan tidak ikut rollback.",
		InputSchema: deleteSiteImageInputSchema,
		Annotations: annotations,
	}, it.deleteSiteImage)
}

func (it *identityTools) uploadSiteImage(ctx context.Context, req *mcp.CallToolRequest, in uploadSiteImageInput) (*mcp.CallToolResult, SiteIdentityOutput, error) {
	raw, err := base64.StdEncoding.DecodeString(in.ImageBase64)
	if err != nil {
		return errorResult("image_base64 harus berupa base64 standar tanpa awalan data:."), SiteIdentityOutput{}, nil
	}
	return it.callSiteImage(ctx, req, http.MethodPost, in.Kind, FileUpload(raw))
}

func (it *identityTools) deleteSiteImage(ctx context.Context, req *mcp.CallToolRequest, in deleteSiteImageInput) (*mcp.CallToolResult, SiteIdentityOutput, error) {
	return it.callSiteImage(ctx, req, http.MethodDelete, in.Kind, nil)
}

// callSiteImage builds the path from kind, which the input schema limits to
// the two known images.
func (it *identityTools) callSiteImage(ctx context.Context, req *mcp.CallToolRequest, method, kind string, body any) (*mcp.CallToolResult, SiteIdentityOutput, error) {
	status, resp, retryAfter, err := callREST(ctx, it.call, apiKeyFromRequest(req), method, "/api/v1/organizer/"+kind, body)
	data, errRes := extractDataForScope(status, resp, retryAfter, err, scopeStorefrontPublish)
	if errRes != nil {
		return errRes, SiteIdentityOutput{}, nil
	}
	var out SiteIdentityOutput
	if err := json.Unmarshal(data, &out); err != nil {
		return errorResult("Respons identitas situs tidak dapat dibaca."), SiteIdentityOutput{}, nil
	}
	return nil, out, nil
}
