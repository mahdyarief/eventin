package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestGetSiteIdentityNullData(t *testing.T) {
	caller := &fakeCaller{
		handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
			return http.StatusOK, []byte(`{"data":null}`), nil
		},
	}
	session, _ := newTestClient(t, caller, testAPIKey)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_site_identity"})
	if err != nil || res.IsError {
		t.Fatalf("get_site_identity null failed: err=%v res=%+v", err, res)
	}
	got := structuredJSON(t, res)
	for _, field := range []string{"app_name", "name", "description", "contact"} {
		if got[field] != "" {
			t.Errorf("expected %s to be empty string, got %#v", field, got[field])
		}
	}
}

func TestListEventsFilteringAndLimits(t *testing.T) {
	type fixture struct {
		ID       string `json:"id"`
		Slug     string `json:"slug"`
		Title    string `json:"title"`
		Status   string `json:"status"`
		StartsAt string `json:"starts_at"`
		Timezone string `json:"timezone"`
		Location string `json:"location"`
	}
	fixtures := make([]fixture, 25)
	for i := range fixtures {
		status := "published"
		location := "Aula Barat"
		title := fmt.Sprintf("Kajian %02d", i)
		if i < 2 {
			status = "draft"
			location = "Masjid TIMUR"
			title = fmt.Sprintf("Draf Khusus %02d", i)
		}
		fixtures[i] = fixture{
			ID:       fmt.Sprintf("019b0000-0000-7000-8000-%012d", i+1),
			Slug:     fmt.Sprintf("acara-%02d", i),
			Title:    title,
			Status:   status,
			StartsAt: "2027-02-01T01:00:00Z",
			Timezone: "Asia/Jakarta",
			Location: location,
		}
	}
	payload, err := json.Marshal(map[string]any{"data": fixtures})
	if err != nil {
		t.Fatalf("marshal fixtures: %v", err)
	}

	caller := &fakeCaller{
		handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
			return http.StatusOK, payload, nil
		},
	}
	session, _ := newTestClient(t, caller, testAPIKey)

	t.Run("default_limit_20_total_before_slice", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "list_events"})
		if err != nil || res.IsError {
			t.Fatalf("list_events failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["total"] != float64(25) {
			t.Fatalf("expected total=25, got %v", got["total"])
		}
		events := got["events"].([]any)
		if len(events) != 20 {
			t.Fatalf("expected default limit 20 events, got %d", len(events))
		}
	})

	t.Run("filter_by_status_draft_without_query", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "list_events",
			Arguments: map[string]any{"status": "draft"},
		})
		if err != nil || res.IsError {
			t.Fatalf("list_events failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["total"] != float64(2) {
			t.Fatalf("expected total=2 for draft, got %v", got["total"])
		}
		events := got["events"].([]any)
		if len(events) != 2 {
			t.Fatalf("expected 2 draft events, got %d", len(events))
		}
		for _, rawItem := range events {
			item := rawItem.(map[string]any)
			if item["status"] != "draft" {
				t.Fatalf("expected draft event, got %#v", item)
			}
		}
	})

	t.Run("filter_by_status_published_without_query", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "list_events",
			Arguments: map[string]any{"status": "published"},
		})
		if err != nil || res.IsError {
			t.Fatalf("list_events failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["total"] != float64(23) {
			t.Fatalf("expected total=23 for published, got %v", got["total"])
		}
		events := got["events"].([]any)
		if len(events) != 20 {
			t.Fatalf("expected 20 published events (default limit), got %d", len(events))
		}
		for _, rawItem := range events {
			item := rawItem.(map[string]any)
			if item["status"] != "published" {
				t.Fatalf("expected published event, got %#v", item)
			}
		}
	})

	t.Run("filter_by_status_and_location_query_case_insensitive", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "list_events",
			Arguments: map[string]any{"status": "draft", "query": "timur", "limit": 1},
		})
		if err != nil || res.IsError {
			t.Fatalf("list_events failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["total"] != float64(2) {
			t.Fatalf("expected total=2 before slice, got %v", got["total"])
		}
		events := got["events"].([]any)
		if len(events) != 1 {
			t.Fatalf("expected 1 event after limit=1, got %d", len(events))
		}
	})

	t.Run("filter_by_title_query_case_insensitive", func(t *testing.T) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "list_events",
			Arguments: map[string]any{"query": "KAJIAN 05"},
		})
		if err != nil || res.IsError {
			t.Fatalf("list_events failed: err=%v res=%+v", err, res)
		}
		got := structuredJSON(t, res)
		if got["total"] != float64(1) {
			t.Fatalf("expected total=1, got %v", got["total"])
		}
	})

	for _, badLimit := range []int{0, 51} {
		t.Run(fmt.Sprintf("reject_limit_%d", badLimit), func(t *testing.T) {
			before := len(caller.snapshot())
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
				Name:      "list_events",
				Arguments: map[string]any{"limit": badLimit},
			})
			if err != nil {
				t.Fatalf("expected tool error, got protocol error: %v", err)
			}
			if !res.IsError {
				t.Fatalf("expected isError=true for limit=%d", badLimit)
			}
			if len(caller.snapshot()) != before {
				t.Fatalf("caller must not be invoked for invalid limit=%d", badLimit)
			}
		})
	}

	t.Run("reject_query_over_100_chars", func(t *testing.T) {
		before := len(caller.snapshot())
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "list_events",
			Arguments: map[string]any{"query": strings.Repeat("a", 101)},
		})
		if err != nil {
			t.Fatalf("expected tool error, got protocol error: %v", err)
		}
		if !res.IsError {
			t.Fatal("expected isError=true for query > 100 chars")
		}
		if len(caller.snapshot()) != before {
			t.Fatal("caller must not be invoked for query > 100 chars")
		}
	})
}

func TestGetEventRejectsInvalidUUIDWithoutCallingCaller(t *testing.T) {
	caller := &fakeCaller{}
	session, _ := newTestClient(t, caller, testAPIKey)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "get_event",
		Arguments: map[string]any{"event_id": "../admin"},
	})
	if err != nil {
		t.Fatalf("expected tool error (not protocol error), got: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected isError=true for ../admin")
	}
	if calls := caller.snapshot(); len(calls) != 0 {
		t.Fatalf("expected caller not to be called, got %+v", calls)
	}
}

func TestRESTAndNetworkErrors(t *testing.T) {
	const eventID = "019b0000-0000-7000-8000-000000000001"
	cases := []struct {
		name         string
		status       int
		body         string
		callErr      error
		wantContains []string
	}{
		{
			name:         "403_forbidden",
			status:       http.StatusForbidden,
			body:         `{"message":"Kunci ini tidak punya hak events.view."}`,
			wantContains: []string{"403:", "Kunci ini tidak punya hak events.view."},
		},
		{
			name:         "404_not_found",
			status:       http.StatusNotFound,
			body:         `{"message":"Acara tidak ditemukan."}`,
			wantContains: []string{"404:", "Acara tidak ditemukan."},
		},
		{
			name:   "422_validation_errors",
			status: http.StatusUnprocessableEntity,
			body: `{
				"message": "Validasi gagal.",
				"errors": [
					{"path": "theme.primary", "message": "kontras kurang"},
					{"path": "seo.title", "message": "terlalu panjang"}
				]
			}`,
			wantContains: []string{"422:", "Validasi gagal.", "theme.primary", "kontras kurang", "seo.title", "terlalu panjang"},
		},
		{
			name:         "500_internal_error",
			status:       http.StatusInternalServerError,
			body:         `{"message":"Terjadi gangguan internal."}`,
			wantContains: []string{"500:", "Terjadi gangguan internal."},
		},
		{
			name:         "network_error",
			callErr:      errors.New("dial tcp timeout"),
			wantContains: []string{"Server tidak dapat dihubungi. Coba lagi."},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			caller := &fakeCaller{
				handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
					return tc.status, []byte(tc.body), tc.callErr
				},
			}
			session, _ := newTestClient(t, caller, testAPIKey)
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
				Name:      "get_event",
				Arguments: map[string]any{"event_id": eventID},
			})
			if err != nil {
				t.Fatalf("expected tool error without protocol error, got: %v", err)
			}
			if !res.IsError {
				t.Fatalf("expected isError=true for %s", tc.name)
			}
			text := resultText(t, res)
			for _, sub := range tc.wantContains {
				if !strings.Contains(text, sub) {
					t.Errorf("error text %q missing %q", text, sub)
				}
			}
		})
	}
}

func TestAllToolsPropagateREST403(t *testing.T) {
	const eventID = "019b0000-0000-7000-8000-000000000001"
	caller := &fakeCaller{
		handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
			return http.StatusForbidden, []byte(`{"message":"Akses ditolak."}`), nil
		},
	}
	session, _ := newTestClient(t, caller, testAPIKey)

	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{name: "get_installation_info"},
		{name: "get_site_identity"},
		{name: "list_events"},
		{name: "get_event", args: map[string]any{"event_id": eventID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
				Name:      tc.name,
				Arguments: tc.args,
			})
			if err != nil {
				t.Fatalf("expected tool error without protocol error, got: %v", err)
			}
			if !res.IsError {
				t.Fatalf("expected isError=true for %s", tc.name)
			}
			text := resultText(t, res)
			if !strings.Contains(text, "403:") || !strings.Contains(text, "Akses ditolak.") {
				t.Fatalf("unexpected error text for %s: %q", tc.name, text)
			}
		})
	}
}

func TestNullDataRejectedForNonNullableTools(t *testing.T) {
	const eventID = "019b0000-0000-7000-8000-000000000001"
	caller := &fakeCaller{
		handle: func(_ context.Context, _, _, _ string, _ any) (int, []byte, error) {
			return http.StatusOK, []byte(`{"data":null}`), nil
		},
	}
	session, _ := newTestClient(t, caller, testAPIKey)

	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{name: "get_installation_info"},
		{name: "get_event", args: map[string]any{"event_id": eventID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
				Name:      tc.name,
				Arguments: tc.args,
			})
			if err != nil {
				t.Fatalf("expected tool error without protocol error, got: %v", err)
			}
			if !res.IsError {
				t.Fatalf("expected isError=true for null data on %s", tc.name)
			}
		})
	}
}
