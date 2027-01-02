package mcpserver_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/mcpserver"
)

const testEventID = "019b0000-0000-7000-8000-000000000001"

// An agent reads an event and sends back what it changed, so the two tools and
// the output must name the same fields.
func TestGetEventReturnsEveryEditableField(t *testing.T) {
	listed, err := newStorefrontTestClient(t, &fakeCaller{}, testAPIKey, true).ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	content := reflect.TypeFor[mcpserver.EventContent]()
	var want []string
	for i := range content.NumField() {
		want = append(want, content.Field(i).Tag.Get("json"))
	}
	slices.Sort(want)

	extra := map[string][]string{"create_event": nil, "update_event": {"event_id", "expected_version"}}
	for _, tool := range listed.Tools {
		ignored, ok := extra[tool.Name]
		if !ok {
			continue
		}
		properties := tool.InputSchema.(map[string]any)["properties"].(map[string]any)
		for _, name := range ignored {
			delete(properties, name)
		}
		if got := slices.Sorted(maps.Keys(properties)); !slices.Equal(got, want) {
			t.Errorf("%s takes %v, get_event returns %v", tool.Name, got, want)
		}
	}
}

func TestEventTools(t *testing.T) {
	const (
		eventPath = "/api/v1/events/" + testEventID
		saved     = `{"data":{"id":"` + testEventID + `","slug":"kajian","title":"Kajian","status":"draft","version":"7","banner_url":"/b.png","registered":9}}`
		forbidden = `{"message":"forbidden"}`
	)
	encoded := base64.StdEncoding.EncodeToString([]byte("gambar"))
	newEvent := map[string]any{
		"slug": "kajian", "title": "Kajian", "location": "Aula", "timezone": "Asia/Jakarta", "capacity": 10,
		"starts_at": "2027-03-07T09:00:00+07:00", "registration_opens_at": "2027-02-01T00:00:00+07:00", "registration_closes_at": "2027-03-06T00:00:00+07:00",
	}
	withStatus := maps.Clone(newEvent)
	withStatus["status"] = "published"

	for _, tc := range []struct {
		name, tool string
		args       map[string]any
		status     int
		response   string
		wantCall   string
		wantBody   string
		wantError  string
	}{
		{"create is always a draft", "create_event", newEvent, 201, saved, "POST /api/v1/events", `"status":"draft"`, ""},
		{"create refuses a status", "create_event", withStatus, 0, "", "", "", "status"},
		{"create without permission", "create_event", newEvent, 403, forbidden, "POST /api/v1/events", "", "`events.edit` atau pembuatnya tidak punya izin `events.create`"},
		{"update sends only what it got", "update_event", map[string]any{"event_id": testEventID, "title": "Baru", "expected_version": "7", "ikhwan_capacity": nil},
			200, saved, "PATCH " + eventPath, `{"expected_version":"7","ikhwan_capacity":null,"title":"Baru"}`, ""},
		{"update refuses a status", "update_event", map[string]any{"event_id": testEventID, "status": "published"}, 0, "", "", "", "status"},
		{"update without a change", "update_event", map[string]any{"event_id": testEventID, "expected_version": "7"}, 0, "", "", "", "minimal satu"},
		{"update path injection", "update_event", map[string]any{"event_id": "../organizer", "title": "x"}, 0, "", "", "", ""},
		{"update without the scope", "update_event", map[string]any{"event_id": testEventID, "title": "x"}, 403, forbidden, "PATCH " + eventPath, "", "`events.edit`"},
		{"update keeps the server message", "update_event", map[string]any{"event_id": testEventID, "title": "x"}, 403, `{"message":"butuh events.edit_published"}`, "PATCH " + eventPath, "", "butuh events.edit_published"},
		{"upload", "upload_event_image", map[string]any{"event_id": testEventID, "image_base64": encoded}, 200, saved, "POST " + eventPath + "/banner", "", ""},
		{"upload data URL", "upload_event_image", map[string]any{"event_id": testEventID, "image_base64": "data:image/png;base64," + encoded}, 0, "", "", "", "base64 standar"},
		{"upload too large", "upload_event_image", map[string]any{"event_id": testEventID, "image_base64": strings.Repeat("A", 4_150_000)}, 0, "", "", "", "maks. 2,9 MB"},
		{"delete image", "delete_event_image", map[string]any{"event_id": testEventID}, 200, saved, "DELETE " + eventPath + "/banner", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &fakeCaller{handle: func(context.Context, string, string, string, any) (int, []byte, error) {
				return tc.status, []byte(tc.response), nil
			}}
			res, err := newStorefrontTestClient(t, caller, testAPIKey, true).
				CallTool(t.Context(), &mcp.CallToolParams{Name: tc.tool, Arguments: tc.args})
			if err != nil {
				t.Fatal(err)
			}
			calls := caller.snapshot()
			if tc.wantCall == "" {
				if len(calls) != 0 || !res.IsError || !strings.Contains(resultText(t, res), tc.wantError) || len(resultText(t, res)) > 1000 {
					t.Fatalf("calls %+v, result %.1000q, want a refusal naming %q", calls, resultText(t, res), tc.wantError)
				}
				return
			}
			if len(calls) != 1 || calls[0].method+" "+calls[0].path != tc.wantCall {
				t.Fatalf("calls = %+v, want %s", calls, tc.wantCall)
			}
			if body, _ := json.Marshal(calls[0].body); !strings.Contains(string(body), tc.wantBody) {
				t.Errorf("body = %s, want %s", body, tc.wantBody)
			}
			text := resultText(t, res)
			if res.IsError != (tc.status >= http.StatusBadRequest) || !strings.Contains(text, tc.wantError) {
				t.Fatalf("isError %v, text %q, want %q", res.IsError, text, tc.wantError)
			}
			if !res.IsError && (!strings.Contains(text, `"version":"7"`) || strings.Contains(text, "registered")) {
				t.Errorf("result = %s", text)
			}
		})
	}
}
