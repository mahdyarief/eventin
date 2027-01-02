package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/app"
	"eventin/internal/handlers"
	"eventin/internal/lib/apikey"
	"eventin/internal/lib/permission"
	"eventin/internal/mcpserver"
	"eventin/internal/middlewares"
)

type mcpKeyHeaderRT struct {
	base http.RoundTripper
	key  string
}

func (rt mcpKeyHeaderRT) RoundTrip(req *http.Request) (*http.Response, error) {
	cloned := req.Clone(req.Context())
	if rt.key != "" {
		cloned.Header.Set(middlewares.HeaderAPIKey, rt.key)
	}
	return rt.base.RoundTrip(cloned)
}

func connectMCPClient(t *testing.T, endpoint, key string) *mcp.ClientSession {
	t.Helper()
	transport := &mcp.StreamableClientTransport{
		Endpoint: endpoint,
		HTTPClient: &http.Client{
			Transport: mcpKeyHeaderRT{base: http.DefaultTransport, key: key},
		},
		DisableStandaloneSSE: true,
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "eventin-test-mcp", Version: "0.1.0"}, nil)
	session, err := client.Connect(t.Context(), transport, nil)
	if err != nil {
		t.Fatalf("connect MCP client to %s: %v", endpoint, err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func mcpStructured(t *testing.T, res *mcp.CallToolResult) map[string]any {
	t.Helper()
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal structured content: %v", err)
	}
	return out
}

func mcpText(res *mcp.CallToolResult) string {
	if len(res.Content) == 0 {
		return ""
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		return ""
	}
	return tc.Text
}

func insertMCPTestKey(t *testing.T, db *sql.DB, name string, scopes []string, expiresAt *time.Time, createdBy uuid.UUID) string {
	t.Helper()
	gen, err := apikey.Generate()
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(t.Context(), `
		INSERT INTO api_keys (name, key_prefix, key_hash, scopes, expires_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		name, gen.Prefix, gen.Hash, "{"+strings.Join(scopes, ",")+"}", expiresAt, createdBy,
	)
	if err != nil {
		t.Fatal(err)
	}
	return gen.Raw
}

func insertMCPTestEvent(t *testing.T, db *sql.DB, title, status string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := db.QueryRowContext(t.Context(), `
		INSERT INTO events (slug, title, speaker, location, gate, starts_at, timezone,
		                    registration_opens_at, registration_closes_at, capacity, status)
		VALUES ('mcp-evt-' || substr(md5(random()::text), 1, 8), $1,
		        'Ustadz MCP', 'Aula MCP', 'Utama', now() + interval '3 days', 'Asia/Jakarta',
		        now(), now() + interval '2 days', 50, $2)
		RETURNING id`, title, status).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func mcpRawPost(t *testing.T, server *fiber.App, host string, headers ...string) int {
	t.Helper()
	st, _, _ := mcpRawPostPayload(t, server, host, `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`, headers...)
	return st
}

func mcpRawPostPayload(t *testing.T, server *fiber.App, host, payload string, headers ...string) (int, string, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader([]byte(payload)))
	req.Host = host
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := server.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("POST /mcp: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get(fiber.HeaderCacheControl), string(raw)
}

func testMCPFlow(t *testing.T, application *app.Application, db *sql.DB, server *fiber.App, superToken string) {
	t.Helper()
	env := &apiKeyTestEnv{
		t:           t,
		application: application,
		db:          db,
		server:      server,
		superToken:  superToken,
	}

	var superID uuid.UUID
	if err := db.QueryRowContext(t.Context(), `SELECT id FROM users WHERE role_id = $1`, permission.RoleSuperUserID).Scan(&superID); err != nil {
		t.Fatal(err)
	}

	// Ensure organizer identity exists for get_site_identity.
	if st, out := env.call(server, http.MethodPut, "/api/v1/organizer", map[string]any{
		"app_name": "Eventin MCP", "name": "Panitia MCP", "description": "Uji MCP", "contact": "mcp@example.com",
	}, "Authorization", "Bearer "+superToken); st != http.StatusOK {
		t.Fatalf("save organizer: %d %v", st, out)
	}

	draftID := insertMCPTestEvent(t, db, "Kajian Draf MCP", "draft")
	otherID := insertMCPTestEvent(t, db, "Kajian Publik MCP", "published")

	expiry := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Second)
	viewKey := insertMCPTestKey(t, db, "mcp-view-expiring", []string{permission.EventsView}, &expiry, superID)
	neverKey := insertMCPTestKey(t, db, "mcp-view-never", []string{permission.EventsView}, nil, superID)

	// Event staff user without global events.view.
	roleSt, roleOut := env.call(server, http.MethodPost, "/api/v1/admin/roles", map[string]any{
		"key": "mcp_staff_no_global_view", "name": "MCP Staff No Global View", "permissions": []string{},
	}, "Authorization", "Bearer "+superToken)
	if roleSt != http.StatusCreated {
		t.Fatalf("create role: %d %v", roleSt, roleOut)
	}
	staffRoleID := uuid.MustParse(roleOut["data"].(map[string]any)["id"].(string))
	staffID, staffToken := env.createVerifiedUser("Staff MCP", "mcpstaff@example.com", "mcpstaff-pass-1", staffRoleID)
	if _, err := db.ExecContext(t.Context(), `
		INSERT INTO event_staff (event_id, user_id, role) VALUES ($1, $2, $3)`,
		draftID, staffID, permission.EventRoleManager); err != nil {
		t.Fatal(err)
	}
	noViewKey := insertMCPTestKey(t, db, "mcp-no-view", []string{}, nil, staffID)

	// 1. /mcp without key, wrong key, session bearer only -> 401.
	for name, headers := range map[string][]string{
		"no key":       {},
		"wrong key":    {middlewares.HeaderAPIKey, "evk_invalid_key_value"},
		"session only": {"Authorization", "Bearer " + superToken},
	} {
		if st := mcpRawPost(t, server, "127.0.0.1", headers...); st != http.StatusUnauthorized {
			t.Fatalf("/mcp %s: got %d, want 401", name, st)
		}
	}

	// 2. GET /mcp with valid key -> 405.
	getReq := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	getReq.Header.Set(middlewares.HeaderAPIKey, viewKey)
	getResp, err := server.Test(getReq, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	getResp.Body.Close()
	if getResp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET /mcp with valid key: got %d, want 405", getResp.StatusCode)
	}

	// 3. SDK client over real loopback TCP calls all four tools; draft event is readable.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srvErr := make(chan error, 1)
	go func() { srvErr <- server.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() {
		_ = server.Shutdown()
		_ = ln.Close()
	})
	endpoint := "http://" + ln.Addr().String() + "/mcp"

	mcpSession := connectMCPClient(t, endpoint, viewKey)
	testMCPReadTools(t, mcpSession, draftID)

	// 4. Key without events.view calling list_events/get_event -> isError 403, staffed event does not leak.
	noViewSession := connectMCPClient(t, endpoint, noViewKey)
	listRes, err := noViewSession.CallTool(t.Context(), &mcp.CallToolParams{Name: "list_events"})
	if err != nil || !listRes.IsError || !strings.Contains(mcpText(listRes), "403") || strings.Contains(mcpText(listRes), "Kajian Draf MCP") {
		t.Fatalf("no-view list_events: err=%v isError=%v text=%q", err, listRes.IsError, mcpText(listRes))
	}
	getRes, err := noViewSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name: "get_event", Arguments: map[string]any{"event_id": draftID.String()},
	})
	if err != nil || !getRes.IsError || !strings.Contains(mcpText(getRes), "403") {
		t.Fatalf("no-view get_event: err=%v isError=%v text=%q", err, getRes.IsError, mcpText(getRes))
	}

	// 5. Event staff using session (without global events.view) still sees their event.
	st, managedOut := env.call(server, http.MethodGet, "/api/v1/manage/events", nil, "Authorization", "Bearer "+staffToken)
	if st != http.StatusOK {
		t.Fatalf("staff session manage/events: %d %v", st, managedOut)
	}
	managedIDs := extractEventIDs(managedOut["data"].([]any))
	if !managedIDs[draftID.String()] || managedIDs[otherID.String()] {
		t.Fatalf("staff session event visibility wrong: %v (want only %s)", managedIDs, draftID)
	}
	if st, out := env.call(server, http.MethodGet, "/api/v1/events/"+draftID.String()+"/summary", nil, "Authorization", "Bearer "+staffToken); st != http.StatusOK {
		t.Fatalf("staff session summary of staffed event: %d %v", st, out)
	}

	// 6 & 8. 50 parallel internal calls bypass low IP limiter; spoofed external header does not.
	testMCPInternalLimiterIsolation(t, application, viewKey)

	// 7. 61st call within a minute using the same key -> 429.
	rateKey := insertMCPTestKey(t, db, "mcp-rate-limit", []string{permission.EventsView}, &expiry, superID)
	for i := range mcpKeyRateLimit {
		if st := mcpRawPost(t, server, "127.0.0.1", middlewares.HeaderAPIKey, rateKey, "X-Forwarded-For", "203.0.113.77"); st != http.StatusOK {
			t.Fatalf("key rate limit call %d: got %d, want 200", i+1, st)
		}
	}
	if st := mcpRawPost(t, server, "127.0.0.1", middlewares.HeaderAPIKey, rateKey, "X-Forwarded-For", "203.0.113.77"); st != http.StatusTooManyRequests {
		t.Fatalf("key rate limit call %d: got %d, want 429", mcpKeyRateLimit+1, st)
	}

	// 9. Host: situs.example from 127.0.0.1 -> 200.
	hostReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, endpoint, bytes.NewReader([]byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)))
	if err != nil {
		t.Fatal(err)
	}
	hostReq.Host = "situs.example"
	hostReq.Header.Set("Content-Type", "application/json")
	hostReq.Header.Set("Accept", "application/json, text/event-stream")
	hostReq.Header.Set(middlewares.HeaderAPIKey, viewKey)
	hostResp, err := http.DefaultClient.Do(hostReq)
	if err != nil {
		t.Fatal(err)
	}
	hostResp.Body.Close()
	if hostResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /mcp with Host situs.example from 127.0.0.1: got %d, want 200", hostResp.StatusCode)
	}

	// 10. Foreign Origin rejected by CrossOrigin (403).
	if st := mcpRawPost(t, server, "127.0.0.1", middlewares.HeaderAPIKey, viewKey, "Origin", "https://evil.example"); st != http.StatusForbidden {
		t.Fatalf("POST /mcp with foreign Origin: got %d, want 403", st)
	}

	// 11. key_expires_at for expiring key, never-expiring key, and session.
	testInstallationKeyExpiry(t, env, viewKey, neverKey, superToken)

	// 12 (T1/R1). JSON-RPC batch payloads (including spoofed Content-Encoding) must be rejected with 400.
	batchCases := []struct {
		payload string
		headers []string
	}{
		{
			payload: `[{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_events","arguments":{}}},{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_events","arguments":{}}}]`,
		},
		{
			payload: `[{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_events","arguments":{}}}]`,
		},
		{
			payload: "  \n\t\xef\xbb\xbf[{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/list\",\"params\":{}}]",
		},
		{
			payload: `[{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_events","arguments":{}}}]`,
			headers: []string{"Content-Encoding", "gzip"},
		},
		{
			payload: `[{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_events","arguments":{}}}]`,
			headers: []string{"Content-Encoding", "foo"},
		},
	}
	for i, tc := range batchCases {
		hdrs := append([]string{middlewares.HeaderAPIKey, viewKey}, tc.headers...)
		st, _, body := mcpRawPostPayload(t, server, "127.0.0.1", tc.payload, hdrs...)
		if st != http.StatusBadRequest {
			t.Fatalf("batch case %d: got %d (%s), want 400", i+1, st, body)
		}
		if strings.Contains(body, "Kajian Draf MCP") || strings.Contains(body, draftID.String()) {
			t.Fatalf("batch case %d executed tool: %s", i+1, body)
		}
	}

	// 13 (T3). /mcp responses carry Cache-Control: no-store.
	st, cacheCtrl, body := mcpRawPostPayload(t, server, "127.0.0.1",
		`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`, middlewares.HeaderAPIKey, viewKey)
	if st != http.StatusOK || !strings.Contains(cacheCtrl, "no-store") {
		t.Fatalf("/mcp Cache-Control: status=%d header=%q body=%s", st, cacheCtrl, body)
	}

	// 14 (T3). /mcp enforces the per-IP limiter (120/min) on unauthenticated guesses.
	for i := range mcpIPRateLimit {
		if st := mcpRawPost(t, server, "127.0.0.1", "X-Forwarded-For", "203.0.113.88"); st != http.StatusUnauthorized {
			t.Fatalf("/mcp IP limit guess %d: got %d, want 401", i+1, st)
		}
	}
	if st := mcpRawPost(t, server, "127.0.0.1", "X-Forwarded-For", "203.0.113.88"); st != http.StatusTooManyRequests {
		t.Fatalf("/mcp IP limit guess %d: got %d, want 429", mcpIPRateLimit+1, st)
	}
}

func testMCPReadTools(t *testing.T, session *mcp.ClientSession, draftID uuid.UUID) {
	t.Helper()
	infoRes, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_installation_info"})
	if err != nil || infoRes.IsError {
		t.Fatalf("get_installation_info: err=%v res=%+v", err, infoRes)
	}
	if _, ok := mcpStructured(t, infoRes)["scopes"]; !ok {
		t.Fatalf("get_installation_info missing scopes: %+v", infoRes.StructuredContent)
	}

	idRes, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_site_identity"})
	if err != nil || idRes.IsError {
		t.Fatalf("get_site_identity: err=%v res=%+v", err, idRes)
	}
	if got := mcpStructured(t, idRes)["app_name"]; got != "Eventin MCP" {
		t.Fatalf("get_site_identity app_name = %v, want Eventin MCP", got)
	}

	listRes, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "list_events", Arguments: map[string]any{"status": "draft"}})
	if err != nil || listRes.IsError {
		t.Fatalf("list_events: err=%v res=%+v", err, listRes)
	}
	if !strings.Contains(mcpText(listRes), draftID.String()) {
		t.Fatalf("list_events did not include draft event %s: %s", draftID, mcpText(listRes))
	}

	evRes, err := session.CallTool(t.Context(), &mcp.CallToolParams{
		Name: "get_event", Arguments: map[string]any{"event_id": draftID.String()},
	})
	if err != nil || evRes.IsError {
		t.Fatalf("get_event: err=%v res=%+v", err, evRes)
	}
	if got := mcpStructured(t, evRes)["status"]; got != "draft" {
		t.Fatalf("get_event status = %v, want draft", got)
	}
}

func testMCPInternalLimiterIsolation(t *testing.T, application *app.Application, key string) {
	t.Helper()
	h := handlers.New(application)
	m := middlewares.New(application)
	lowApp := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(application.Logger)})
	v1 := lowApp.Group("/api/v1", middlewares.RateLimit(3, false, nil))
	v1.Get("/manage/events", m.AuthorizationOrKey(permission.EventsView), h.Event.Manage)

	caller := mcpserver.NewFiberCaller(lowApp, "localhost")
	var wg sync.WaitGroup
	errs := make(chan int, 50)
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st, _, err := caller.Call(context.Background(), key, http.MethodGet, "/api/v1/manage/events", nil)
			if err != nil || st != http.StatusOK {
				errs <- st
			}
		}()
	}
	wg.Wait()
	close(errs)
	for st := range errs {
		t.Fatalf("parallel internal call failed with status %d (want 200)", st)
	}

	// External calls with spoofed internal header still hit the IP limit.
	var last int
	for range 4 {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/manage/events", nil)
		req.Header.Set(middlewares.HeaderAPIKey, key)
		req.Header.Set("X-Internal-Call", "true")
		resp, err := lowApp.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		last = resp.StatusCode
		resp.Body.Close()
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("4th external call with spoofed header: got %d, want 429", last)
	}
}

func testInstallationKeyExpiry(t *testing.T, env *apiKeyTestEnv, expiringKey, neverKey, sessionToken string) {
	t.Helper()
	st, out := env.call(env.server, http.MethodGet, "/api/v1/installation", nil, middlewares.HeaderAPIKey, expiringKey)
	if st != http.StatusOK {
		t.Fatalf("installation expiring key: %d %v", st, out)
	}
	expData := out["data"].(map[string]any)
	expVal, ok := expData["key_expires_at"]
	if !ok {
		t.Fatalf("expiring key missing key_expires_at: %v", expData)
	}
	if s, isStr := expVal.(string); !isStr || s == "" {
		t.Fatalf("expiring key key_expires_at = %#v, want RFC3339 string", expVal)
	}

	st, out = env.call(env.server, http.MethodGet, "/api/v1/installation", nil, middlewares.HeaderAPIKey, neverKey)
	if st != http.StatusOK {
		t.Fatalf("installation never-expiring key: %d %v", st, out)
	}
	neverData := out["data"].(map[string]any)
	if val, ok := neverData["key_expires_at"]; !ok || val != nil {
		t.Fatalf("never-expiring key key_expires_at present=%v val=%#v, want present null", ok, val)
	}

	st, out = env.call(env.server, http.MethodGet, "/api/v1/installation", nil, "Authorization", "Bearer "+sessionToken)
	if st != http.StatusOK {
		t.Fatalf("installation session: %d %v", st, out)
	}
	sessData := out["data"].(map[string]any)
	if _, ok := sessData["key_expires_at"]; ok {
		t.Fatalf("session response must omit key_expires_at, got %v", sessData)
	}
	if scopes, ok := sessData["scopes"].([]any); !ok || len(scopes) != 0 {
		t.Fatalf("session scopes = %#v, want empty array", sessData["scopes"])
	}
}

func extractEventIDs(items []any) map[string]bool {
	out := make(map[string]bool, len(items))
	for _, raw := range items {
		if m, ok := raw.(map[string]any); ok {
			if id, ok := m["id"].(string); ok {
				out[id] = true
			}
		}
	}
	return out
}
