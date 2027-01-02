package mcpserver

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	scopeEventsEdit = "events.edit"
	eventsPath      = "/api/v1/events"
	// maxEventImageBytes keeps the base64 copy and its JSON inside the 4 MiB
	// request body limit; REST takes the full 3 MB.
	maxEventImageBytes = 3*1024*1024 - 64*1024
)

var eventIDField = map[string]any{"type": "string", "format": "uuid", "description": "UUID acara."}

var (
	createEventInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"slug", "title", "location", "starts_at", "timezone", "registration_opens_at", "registration_closes_at", "capacity"},
		"properties":           eventContentFields,
	})
	updateEventInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"event_id"},
		"properties":           updateEventFields(),
	})
	uploadEventImageInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"event_id", "image_base64"},
		"properties": map[string]any{
			"event_id": eventIDField,
			"image_base64": map[string]any{
				"type":        "string",
				"minLength":   1,
				"description": "Isi berkas JPG, PNG, atau WebP (maks. 2,9 MB lewat tool ini) dalam base64 standar, tanpa awalan data:.",
			},
		},
	})
	deleteEventImageInputSchema = mustMarshalSchema(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"event_id"},
		"properties":           map[string]any{"event_id": eventIDField},
	})
)

func updateEventFields() map[string]any {
	fields := maps.Clone(eventContentFields)
	fields["event_id"] = eventIDField
	fields["expected_version"] = map[string]any{
		"type":        "string",
		"minLength":   1,
		"description": "version dari get_event atau hasil tulis terakhir. Server menolak (409) bila acara sudah berubah sejak itu.",
	}
	return fields
}

type uploadEventImageInput struct {
	EventID     string `json:"event_id"`
	ImageBase64 string `json:"image_base64"`
}

type deleteEventImageInput struct {
	EventID string `json:"event_id"`
}

type eventTools struct {
	call      Caller
	publicURL string
}

func registerEventTools(server *mcp.Server, call Caller, opts Options) {
	et := &eventTools{call: call, publicURL: strings.TrimRight(opts.PublicURL, "/")}
	destructive := &mcp.ToolAnnotations{DestructiveHint: boolPtr(true)}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_event",
		Description: "Buat acara baru sebagai draf. Acara baru terlihat publik setelah diterbitkan manusia dari panel; tidak ada tool untuk menerbitkan.",
		InputSchema: createEventInputSchema,
		Annotations: &mcp.ToolAnnotations{DestructiveHint: boolPtr(false)},
	}, et.createEvent)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_event",
		Description: "Ubah sebagian isian acara; isian yang tidak dikirim tidak berubah, dan status tidak dapat diubah. Acara yang bukan draf butuh hak events.edit_published, perubahannya langsung terlihat pengunjung, dan pengingat email terjadwal ikut disesuaikan. Kirim expected_version dari get_event.",
		InputSchema: updateEventInputSchema,
		Annotations: destructive,
	}, et.updateEvent)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "upload_event_image",
		Description: "Pasang atau ganti gambar/poster acara. Acara yang bukan draf butuh hak events.edit_published. Untuk berkas besar, kirim multipart ke POST /api/v1/events/<event_id>/banner dengan kunci API yang sama.",
		InputSchema: uploadEventImageInputSchema,
		Annotations: destructive,
	}, et.uploadEventImage)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_event_image",
		Description: "Hapus gambar/poster acara. Acara yang bukan draf butuh hak events.edit_published.",
		InputSchema: deleteEventImageInputSchema,
		Annotations: destructive,
	}, et.deleteEventImage)
}

func (et *eventTools) createEvent(ctx context.Context, req *mcp.CallToolRequest, in map[string]json.RawMessage) (*mcp.CallToolResult, EventDetailOutput, error) {
	body := maps.Clone(in)
	body["status"] = json.RawMessage(`"draft"`)
	// The creator of the key also needs events.create, which is not a scope.
	return et.send(ctx, req, http.MethodPost, eventsPath, body, scopeEventsEdit+"` atau pembuatnya tidak punya izin `events.create")
}

func (et *eventTools) updateEvent(ctx context.Context, req *mcp.CallToolRequest, in map[string]json.RawMessage) (*mcp.CallToolResult, EventDetailOutput, error) {
	body := maps.Clone(in)
	var eventID string
	if err := json.Unmarshal(body["event_id"], &eventID); err != nil {
		return errorResult(errEventID), EventDetailOutput{}, nil
	}
	delete(body, "event_id")
	_, versioned := body["expected_version"]
	if len(body) == 0 || (versioned && len(body) == 1) {
		return errorResult("Isi minimal satu isian acara yang ingin diubah."), EventDetailOutput{}, nil
	}
	return et.sendTo(ctx, req, http.MethodPatch, eventID, "", body)
}

func (et *eventTools) uploadEventImage(ctx context.Context, req *mcp.CallToolRequest, in uploadEventImageInput) (*mcp.CallToolResult, EventDetailOutput, error) {
	// Not a schema maxLength: that error repeats the whole image to the agent.
	if len(in.ImageBase64) > base64.StdEncoding.EncodedLen(maxEventImageBytes) {
		return errorResult("Gambar terlalu besar untuk tool ini (maks. 2,9 MB). Kirim berkas sampai 3 MB lewat multipart ke POST /api/v1/events/<event_id>/banner."), EventDetailOutput{}, nil
	}
	raw, err := base64.StdEncoding.DecodeString(in.ImageBase64)
	if err != nil {
		return errorResult("image_base64 harus berupa base64 standar tanpa awalan data:."), EventDetailOutput{}, nil
	}
	return et.sendTo(ctx, req, http.MethodPost, in.EventID, "/banner", FileUpload(raw))
}

func (et *eventTools) deleteEventImage(ctx context.Context, req *mcp.CallToolRequest, in deleteEventImageInput) (*mcp.CallToolResult, EventDetailOutput, error) {
	return et.sendTo(ctx, req, http.MethodDelete, in.EventID, "/banner", nil)
}

const errEventID = "event_id harus berupa UUID yang valid."

// sendTo parses eventID first, so it can never reshape the REST path.
func (et *eventTools) sendTo(ctx context.Context, req *mcp.CallToolRequest, method, eventID, suffix string, body any) (*mcp.CallToolResult, EventDetailOutput, error) {
	id, err := uuid.Parse(eventID)
	if err != nil {
		return errorResult(errEventID), EventDetailOutput{}, nil
	}
	return et.send(ctx, req, method, eventsPath+"/"+id.String()+suffix, body, scopeEventsEdit)
}

func (et *eventTools) send(ctx context.Context, req *mcp.CallToolRequest, method, path string, body any, scope string) (*mcp.CallToolResult, EventDetailOutput, error) {
	status, resp, retryAfter, err := callREST(ctx, et.call, apiKeyFromRequest(req), method, path, body)
	data, errRes := extractDataForScope(status, resp, retryAfter, err, scope)
	return eventDetailResult(data, errRes, et.publicURL)
}
