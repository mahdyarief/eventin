package mcpserver_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-migrate/migrate/v4"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"eventin/internal/app"
	"eventin/internal/handlers"
	"eventin/internal/lib"
	"eventin/internal/lib/apperr"
	"eventin/internal/lib/permission"
	"eventin/internal/mcpserver"
	"eventin/internal/middlewares"
	"eventin/internal/repositories"
)

// TestStorefrontToolsAgainstRealREST exercises the stage-1 MCP tools directly
// against the PR 1.3 storefront handlers, ErrorHandler, and PostgreSQL 18.
func TestStorefrontToolsAgainstRealREST(t *testing.T) {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" && os.Getenv("REQUIRE_INTEGRATION") == "1" {
		t.Fatal("TEST_DB_DSN must be set when REQUIRE_INTEGRATION=1")
	}
	if dsn == "" {
		t.Skip("TEST_DB_DSN not set")
	}

	migDB, err := lib.OpenDB(dsn)
	if err != nil {
		t.Fatalf("open migration db: %v", err)
	}
	mig, err := lib.NewMigrator(migDB)
	if err != nil {
		_ = migDB.Close()
		t.Fatalf("create migrator: %v", err)
	}
	if err := mig.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		_, _ = mig.Close()
		t.Fatalf("apply migrations: %v", err)
	}
	_, _ = mig.Close()

	db, err := lib.OpenDB(dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	adminID := uuid.New()
	pubOnlyID := uuid.New()
	if _, err := db.ExecContext(ctx, `
		UPDATE storefront_state SET live_number = NULL, draft_number = NULL;
		DELETE FROM storefront_revisions;
		DELETE FROM organizer;
	`); err != nil {
		t.Fatalf("reset storefront tables: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO users (id, name, email, role) VALUES
			($1, 'Admin Uji', $2, 'admin'),
			($3, 'Publisher Uji', $4, 'user')`,
		adminID, "admin-"+adminID.String()+"@example.com",
		pubOnlyID, "pub-"+pubOnlyID.String()+"@example.com"); err != nil {
		t.Fatalf("insert test users: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), `UPDATE storefront_state SET live_number = NULL, draft_number = NULL; DELETE FROM storefront_revisions; DELETE FROM organizer; DELETE FROM users WHERE id IN ($1, $2)`, adminID, pubOnlyID)
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	application := &app.Application{
		Logger:       logger,
		DB:           db,
		Repositories: repositories.New(db, nil),
	}
	h := handlers.New(application)
	m := middlewares.New(application)

	fiberApp := fiber.New(fiber.Config{ErrorHandler: middlewares.ErrorHandler(logger)})
	testAuth := func(c fiber.Ctx) error {
		switch c.Get(middlewares.HeaderAPIKey) {
		case "admin-synth-key":
			lib.ContextSetUID(c, adminID)
			lib.ContextSetAccess(c, permission.Access{UserID: adminID, IsSuperuser: true})
			return c.Next()
		case "publish-only-synth-key":
			lib.ContextSetUID(c, pubOnlyID)
			lib.ContextSetAccess(c, permission.Access{UserID: pubOnlyID, Perms: permission.NewSet(permission.StorefrontPublish)})
			return c.Next()
		case "plain-synth-key":
			plainID := uuid.New()
			lib.ContextSetUID(c, plainID)
			lib.ContextSetAccess(c, permission.Access{UserID: plainID})
			return c.Next()
		default:
			return apperr.New(apperr.KindUnauthorized, "Kunci API tidak valid, kedaluwarsa, atau dicabut.")
		}
	}

	v1 := fiberApp.Group("/api/v1")
	sf := v1.Group("/storefront", testAuth)
	canEdit := m.RequirePermission(permission.StorefrontEdit)
	canPublish := m.RequirePermission(permission.StorefrontPublish)
	sf.Get("/", canEdit, h.Storefront.Get)
	sf.Patch("/draft", canEdit, h.Storefront.PatchDraft)
	sf.Delete("/draft", canEdit, h.Storefront.DiscardDraft)
	sf.Post("/publish", canPublish, h.Storefront.Publish)
	sf.Post("/rollback", canPublish, h.Storefront.Rollback)
	sf.Get("/revisions", canEdit, h.Storefront.ListRevisions)
	sf.Get("/export", canEdit, h.Storefront.Export)
	sf.Post("/import", canEdit, h.Storefront.Import)
	org := v1.Group("/organizer", testAuth)
	org.Get("/", h.Organizer.Get)
	org.Put("/", m.RequirePermission(permission.StorefrontPublish), h.Organizer.Save)

	caller := mcpserver.NewFiberCaller(fiberApp, "acara.example.test")
	admin := newStorefrontTestClient(t, caller, "admin-synth-key", true)
	pubOnly := newStorefrontTestClient(t, caller, "publish-only-synth-key", true)
	plain := newStorefrontTestClient(t, caller, "plain-synth-key", true)
	anon := newStorefrontTestClient(t, caller, "", true)

	callOK := func(s *mcp.ClientSession, name string, args map[string]any) map[string]any {
		t.Helper()
		res, err := s.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || res.IsError {
			t.Fatalf("%s failed: err=%v text=%q", name, err, resultText(t, res))
		}
		return structuredJSON(t, res)
	}
	callErrContains := func(s *mcp.ClientSession, name string, args map[string]any, subs ...string) {
		t.Helper()
		res, err := s.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil || !res.IsError {
			t.Fatalf("%s expected isError=true, got err=%v res=%+v", name, err, res)
		}
		text := resultText(t, res)
		for _, sub := range subs {
			if !strings.Contains(text, sub) {
				t.Errorf("%s error %q missing %q", name, text, sub)
			}
		}
	}

	initView := callOK(admin, "get_storefront", map[string]any{})
	if initView["live_revision"] != float64(0) || initView["head_revision"] != float64(0) {
		t.Fatalf("unexpected initial view: %#v", initView)
	}
	callErrContains(admin, "get_storefront", map[string]any{"revision": "draft"}, "404:")
	callErrContains(admin, "get_storefront", map[string]any{"revision": 999}, "404:", "Revisi 999 tidak ditemukan.")
	callErrContains(admin, "update_theme", map[string]any{"expected_revision": 0, "tokens": map[string]any{"primary": "#ffffff", "accent": "#000000"}}, "422:", "theme.primary", "theme.accent", "terhadap primary_foreground")

	rev1 := callOK(admin, "update_theme", map[string]any{"expected_revision": 0, "tokens": map[string]any{"primary": "#1D5F8A"}, "note": "Biru"})
	if rev1["draft_revision"] != float64(1) {
		t.Fatalf("expected draft_revision=1, got %#v", rev1)
	}
	rev2 := callOK(admin, "update_seo", map[string]any{"expected_revision": 1, "title": "Acara Uji", "description": "Desk"})
	if rev2["draft_revision"] != float64(2) {
		t.Fatalf("expected draft_revision=2, got %#v", rev2)
	}
	callErrContains(admin, "update_theme", map[string]any{"expected_revision": 1, "tokens": map[string]any{"primary": "#1d5f8a"}}, "409:", "baca `get_storefront`")

	pub := callOK(admin, "publish_storefront", map[string]any{"revision": 2})
	if pub["previous_revision"] != float64(0) || pub["live_revision"] != float64(2) {
		t.Fatalf("unexpected publish output: %#v", pub)
	}
	exported := callOK(admin, "export_storefront", map[string]any{})
	imported := callOK(admin, "import_storefront", map[string]any{"expected_revision": 2, "document": exported})
	if imported["draft_revision"] != float64(3) || len(imported["reminders"].([]any)) != 1 {
		t.Fatalf("unexpected import output: %#v", imported)
	}
	discarded := callOK(admin, "discard_storefront_draft", map[string]any{"expected_revision": 3})
	if discarded["live_revision"] != float64(2) {
		t.Fatalf("unexpected discard output: %#v", discarded)
	}
	rb := callOK(admin, "rollback_storefront", map[string]any{"revision": 0, "expected_live_revision": 2})
	if rb["live_revision"] != float64(4) || rb["restored_from"] != float64(0) {
		t.Fatalf("unexpected rollback output: %#v", rb)
	}
	page1 := callOK(admin, "list_storefront_revisions", map[string]any{"limit": 2})
	if page1["next_before"] == nil {
		t.Fatalf("expected next_before on page 1: %#v", page1)
	}

	callErrContains(admin, "update_site_identity", map[string]any{"name": "Tanpa AppName"}, "app_name", "name")
	created := callOK(admin, "update_site_identity", map[string]any{"app_name": "Eventin Uji", "name": "Panitia Uji"})
	if created["app_name"] != "Eventin Uji" || created["name"] != "Panitia Uji" {
		t.Fatalf("unexpected identity output: %#v", created)
	}

	// Publish-only key can publish and rollback via MCP without storefront.edit,
	// while draft/read tools remain denied with 403 storefront.edit.
	draftForPubOnly := callOK(admin, "update_theme", map[string]any{"expected_revision": 4, "tokens": map[string]any{"primary": "#1d5f8a"}})
	pubOnlyDraftRev := draftForPubOnly["draft_revision"].(float64)
	callErrContains(pubOnly, "get_storefront", map[string]any{}, "403:", "storefront.edit")
	callErrContains(pubOnly, "update_theme", map[string]any{"expected_revision": pubOnlyDraftRev, "tokens": map[string]any{"primary": "#265c4b"}}, "403:", "storefront.edit")
	pubOnlyOut := callOK(pubOnly, "publish_storefront", map[string]any{"revision": pubOnlyDraftRev})
	if pubOnlyOut["previous_revision"] != float64(4) || pubOnlyOut["live_revision"] != pubOnlyDraftRev {
		t.Fatalf("publish-only publish_storefront output: %#v", pubOnlyOut)
	}
	rbPubOnly := callOK(pubOnly, "rollback_storefront", map[string]any{"revision": 0, "expected_live_revision": pubOnlyDraftRev})
	if rbPubOnly["live_revision"] != float64(6) || rbPubOnly["restored_from"] != float64(0) {
		t.Fatalf("publish-only rollback_storefront output: %#v", rbPubOnly)
	}

	callErrContains(anon, "get_storefront", map[string]any{}, "401:")
	callErrContains(plain, "update_theme", map[string]any{"expected_revision": 6, "tokens": map[string]any{"primary": "#1d5f8a"}}, "403:", "storefront.edit")
	callErrContains(plain, "publish_storefront", map[string]any{"revision": 6}, "403:", "storefront.publish")
	callErrContains(plain, "update_site_identity", map[string]any{"name": "X"}, "403:", "storefront.publish")
}
