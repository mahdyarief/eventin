package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/middlewares"
)

// assertControlCharactersRefused tries names that would break email subjects
// with a session, an API key and the MCP tool. None may change the identity.
func assertControlCharactersRefused(t *testing.T, env *apiKeyTestEnv, agent *mcp.ClientSession, publishKey string) {
	t.Helper()
	before := callMCPToolOK(t, agent, "get_site_identity", map[string]any{})
	for field, label := range map[string]string{"app_name": "Nama aplikasi", "name": "Nama penyelenggara"} {
		want := label + " tidak boleh memuat baris baru atau karakter kontrol."
		for _, value := range []string{"Masjid\nUji", "Masjid\r\nBcc: a@example.com", "Masjid\x00Uji", "Masjid\tUji", "Masjid\u2028Uji"} {
			identity := map[string]any{"app_name": "Kajian", "name": "Panitia", "description": "", "contact": ""}
			identity[field] = value
			for caller, header := range map[string][]string{
				"session": {"Authorization", "Bearer " + env.superToken},
				"API key": {middlewares.HeaderAPIKey, publishKey},
			} {
				status, out := env.call(env.server, http.MethodPut, "/api/v1/organizer", identity, header...)
				if message, _ := out["message"].(string); status != http.StatusBadRequest || message != want {
					t.Errorf("%s=%q with %s: %d %v, want 400 %q", field, value, caller, status, out, want)
				}
			}
			res, err := agent.CallTool(t.Context(), &mcp.CallToolParams{Name: "update_site_identity", Arguments: map[string]any{field: value}})
			if err != nil || !res.IsError || !strings.Contains(mcpText(res), want) {
				t.Errorf("%s=%q over MCP: err=%v text=%q", field, value, err, mcpText(res))
			}
		}
	}
	after := callMCPToolOK(t, agent, "get_site_identity", map[string]any{})
	if after["app_name"] != before["app_name"] || after["name"] != before["name"] {
		t.Errorf("identity changed from %v to %v", before, after)
	}
}
