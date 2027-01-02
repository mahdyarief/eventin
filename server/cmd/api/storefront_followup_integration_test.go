package main

import (
	"database/sql"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"eventin/internal/lib/permission"
	"eventin/internal/lib/storefront"
	"eventin/internal/middlewares"
)

func assertPublishOnlyKeyRestrictions(t *testing.T, env *apiKeyTestEnv, db *sql.DB, endpoint, editKey, pubOnlyKey string) {
	t.Helper()
	editAgent := connectMCPClient(t, endpoint, editKey)
	pubAgent := connectMCPClient(t, endpoint, pubOnlyKey)

	// Prepare a draft with an edit-scoped key.
	draft := callMCPToolOK(t, editAgent, "update_theme", map[string]any{
		"expected_revision": 4,
		"tokens":            map[string]any{"primary": "#1d5f8a"},
		"note":              "Draf untuk kunci terbit-saja",
	})
	draftRev := int(draft["draft_revision"].(float64))

	// Publish-only key cannot read, preview, edit, import, export, or discard drafts.
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"get_storefront", map[string]any{}},
		{"update_theme", map[string]any{"expected_revision": draftRev, "tokens": map[string]any{"primary": "#265c4b"}}},
		{"update_seo", map[string]any{"expected_revision": draftRev, "title": "Ditolak"}},
		{"discard_storefront_draft", map[string]any{"expected_revision": draftRev}},
		{"preview_storefront", map[string]any{"revision": draftRev}},
		{"list_storefront_revisions", map[string]any{}},
		{"export_storefront", map[string]any{}},
		{"import_storefront", map[string]any{"expected_revision": draftRev, "document": map[string]any{"format": storefront.DocumentFormat}}},
	} {
		callMCPToolErr(t, pubAgent, tc.name, tc.args, "403", "storefront.edit")
	}

	// Publish-only key CAN publish and rollback via MCP without storefront.edit.
	pub := callMCPToolOK(t, pubAgent, "publish_storefront", map[string]any{"revision": draftRev})
	if int(pub["live_revision"].(float64)) != draftRev || int(pub["previous_revision"].(float64)) != 4 {
		t.Fatalf("publish-only publish_storefront = %#v, want live=%d previous=4", pub, draftRev)
	}
	rb := callMCPToolOK(t, pubAgent, "rollback_storefront", map[string]any{
		"revision":               0,
		"expected_live_revision": draftRev,
	})
	if int(rb["restored_from"].(float64)) != 0 || int(rb["live_revision"].(float64)) != draftRev+1 {
		t.Fatalf("publish-only rollback_storefront = %#v", rb)
	}

	// Verify revision row count stayed strictly +2 (publish did not insert, rollback inserted 1).
	var head int
	if err := db.QueryRowContext(t.Context(), `SELECT live_number FROM storefront_state WHERE singleton = true`).Scan(&head); err != nil || head != draftRev+1 {
		t.Fatalf("unexpected live_number after pub-only flow: %d err=%v", head, err)
	}
	// Reset to revision 4 as live so subsequent tests start cleanly.
	_, _ = env.call(env.server, http.MethodPost, "/api/v1/storefront/rollback",
		map[string]any{"revision": 0, "expected_live_revision": head},
		middlewares.HeaderAPIKey, pubOnlyKey)
}

func assertStorefrontPerMinuteRateLimits(t *testing.T, env *apiKeyTestEnv, server *fiber.App, db *sql.DB, superID uuid.UUID, superToken string) {
	t.Helper()
	cases := []struct {
		name     string
		scopes   []string
		method   string
		path     string
		body     any
		wantSess int
	}{
		{
			name:     "preview_mint_20_per_min",
			scopes:   []string{permission.StorefrontEdit},
			method:   http.MethodPost,
			path:     "/api/v1/storefront/revisions/99999/preview",
			wantSess: http.StatusNotFound,
		},
		{
			name:     "draft_patch_20_per_min",
			scopes:   []string{permission.StorefrontEdit},
			method:   http.MethodPatch,
			path:     "/api/v1/storefront/draft",
			body:     map[string]any{"expected_revision": 99999, "theme": map[string]any{"primary": "#1d5f8a"}},
			wantSess: http.StatusConflict,
		},
		{
			name:     "draft_delete_20_per_min",
			scopes:   []string{permission.StorefrontEdit},
			method:   http.MethodDelete,
			path:     "/api/v1/storefront/draft",
			body:     map[string]any{"expected_revision": 99999},
			wantSess: http.StatusConflict,
		},
		{
			name:     "import_20_per_min",
			scopes:   []string{permission.StorefrontEdit},
			method:   http.MethodPost,
			path:     "/api/v1/storefront/import",
			body:     map[string]any{"expected_revision": 99999},
			wantSess: http.StatusUnprocessableEntity,
		},
		{
			name:     "organizer_put_20_per_min",
			scopes:   []string{permission.StorefrontPublish},
			method:   http.MethodPut,
			path:     "/api/v1/organizer",
			body:     map[string]any{},
			wantSess: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			key := insertMCPTestKey(t, db, "limit-"+tc.name, tc.scopes, nil, superID)
			for i := range storefrontWriteRateLimit {
				st, out := env.call(server, tc.method, tc.path, tc.body, middlewares.HeaderAPIKey, key)
				if st == http.StatusTooManyRequests {
					t.Fatalf("%s call %d/%d hit 429 too early: %v", tc.name, i+1, storefrontWriteRateLimit, out)
				}
			}
			st, out := env.call(server, tc.method, tc.path, tc.body, middlewares.HeaderAPIKey, key)
			if st != http.StatusTooManyRequests {
				t.Fatalf("%s call %d got %d %v, want 429", tc.name, storefrontWriteRateLimit+1, st, out)
			}
			// Session users remain exempt from the per-API-key budget.
			sessSt, sessOut := env.call(server, tc.method, tc.path, tc.body, "Authorization", "Bearer "+superToken)
			if sessSt != tc.wantSess {
				t.Fatalf("%s session call got %d %v, want %d", tc.name, sessSt, sessOut, tc.wantSess)
			}
		})
	}
}
