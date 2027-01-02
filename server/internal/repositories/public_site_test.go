package repositories

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"eventin/internal/lib"
	"eventin/internal/lib/storefront"
)

func TestDecodePublicSite(t *testing.T) {
	t.Run("empty row falls back to default config", func(t *testing.T) {
		got, err := decodePublicSite("  ", "  ", nil)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if got.AppName != "" || got.Description != "" || len(got.Storefront.Theme) != 0 {
			t.Fatalf("unexpected site: %+v", got)
		}
	})

	t.Run("low contrast valid hex still loads", func(t *testing.T) {
		raw := []byte(`{"schema_version":1,"theme":{"primary":"#FFFF00"},"seo":{"title":"Kajian"}}`)
		got, err := decodePublicSite(" Masjid ", " Desk ", raw)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if got.AppName != "Masjid" || got.Description != "Desk" {
			t.Fatalf("unexpected organizer: %+v", got)
		}
		if got.Storefront.Theme["primary"] != "#ffff00" || got.Storefront.SEO.Title != "Kajian" {
			t.Fatalf("unexpected storefront: %+v", got.Storefront)
		}
	})

	t.Run("invalid stored config returns error", func(t *testing.T) {
		raw := []byte(`{"schema_version":1,"theme":{"primary":"not-hex"},"seo":{}}`)
		if _, err := decodePublicSite("Masjid", "", raw); err == nil {
			t.Fatal("expected error for invalid hex config")
		}
	})
}

func openIsolatedSiteTestDB(t *testing.T) *PublicSiteRepository {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" && os.Getenv("REQUIRE_INTEGRATION") == "1" {
		t.Fatal("TEST_DB_DSN must be set when REQUIRE_INTEGRATION=1")
	}
	if dsn == "" {
		t.Skip("TEST_DB_DSN not set")
	}

	schema := fmt.Sprintf("public_site_test_%d", time.Now().UnixNano())
	adminDB, err := lib.OpenDB(dsn)
	if err != nil {
		t.Fatalf("open admin db: %v", err)
	}
	t.Cleanup(func() { _ = adminDB.Close() })

	if _, err := adminDB.Exec(`CREATE SCHEMA ` + schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = adminDB.Exec(`DROP SCHEMA IF EXISTS ` + schema + ` CASCADE`)
	})

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DB_DSN: %v", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()

	db, err := lib.OpenDB(u.String())
	if err != nil {
		t.Fatalf("open isolated db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
		CREATE TABLE organizer (
			singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
			app_name text NOT NULL CHECK (char_length(app_name) BETWEEN 1 AND 60),
			name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
			description text NOT NULL CHECK (char_length(description) <= 500),
			contact text NOT NULL CHECK (char_length(contact) <= 250),
			logo_file text NOT NULL DEFAULT '',
			icon_file text NOT NULL DEFAULT '',
			hero_file text NOT NULL DEFAULT '',
			hero_hidden boolean NOT NULL DEFAULT false
		);
		CREATE TABLE storefront_revisions (
			number integer PRIMARY KEY CHECK (number > 0),
			schema_version smallint NOT NULL,
			config jsonb NOT NULL CHECK (jsonb_typeof(config) = 'object')
		);
		CREATE TABLE storefront_state (
			singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
			live_number integer REFERENCES storefront_revisions (number),
			draft_number integer REFERENCES storefront_revisions (number)
		);
	`)
	if err != nil {
		t.Fatalf("create tables: %v", err)
	}
	return &PublicSiteRepository{BaseRepository: BaseRepository{DB: db}}
}

func TestPublicSiteRepositoryGet(t *testing.T) {
	ctx := context.Background()
	repo := openIsolatedSiteTestDB(t)

	// No organizer row and no storefront_state row.
	got, err := repo.Get(ctx)
	if err != nil {
		t.Fatalf("empty db: %v", err)
	}
	if got.AppName != "" || got.Description != "" || len(got.Storefront.Theme) != 0 || got.Storefront.SchemaVersion != storefront.SchemaVersion {
		t.Fatalf("empty db unexpected site: %+v", got)
	}

	// Draft exists, live_number is NULL: draft must not leak.
	_, err = repo.DB.ExecContext(ctx, `
		INSERT INTO storefront_revisions (number, schema_version, config)
		VALUES (1, 1, '{"schema_version":1,"theme":{"primary":"#1d5f8a"},"seo":{"title":"Draf"}}');
		INSERT INTO storefront_state (singleton, live_number, draft_number) VALUES (true, NULL, 1);
	`)
	if err != nil {
		t.Fatalf("seed draft: %v", err)
	}
	got, err = repo.Get(ctx)
	if err != nil {
		t.Fatalf("draft only: %v", err)
	}
	if len(got.Storefront.Theme) != 0 || got.Storefront.SEO.Title != "" {
		t.Fatalf("draft leaked into live site: %+v", got.Storefront)
	}

	// Publish revision 1, add newer draft revision 2, and save organizer.
	_, err = repo.DB.ExecContext(ctx, `
		INSERT INTO organizer (app_name, name, description, contact, logo_file, icon_file, hero_file, hero_hidden)
		VALUES ('Masjid Al-Falah', 'DKM Al-Falah', 'Kajian rutin setiap pekan.', 'info@example.com', 'logo.png', 'ikon.png', 'hero.jpg', true);
		INSERT INTO storefront_revisions (number, schema_version, config)
		VALUES (2, 1, '{"schema_version":1,"theme":{"primary":"#7c3f00"},"seo":{"title":"Draf Baru"}}');
		UPDATE storefront_state SET live_number = 1, draft_number = 2 WHERE singleton;
	`)
	if err != nil {
		t.Fatalf("seed live and draft: %v", err)
	}
	got, err = repo.Get(ctx)
	if err != nil {
		t.Fatalf("live site: %v", err)
	}
	if got.AppName != "Masjid Al-Falah" || got.Description != "Kajian rutin setiap pekan." || got.LogoFile != "logo.png" || got.IconFile != "ikon.png" || got.HeroFile != "hero.jpg" || !got.HeroHidden {
		t.Fatalf("unexpected organizer: %+v", got)
	}
	if got.Storefront.Theme["primary"] != "#1d5f8a" || got.Storefront.SEO.Title != "Draf" {
		t.Fatalf("unexpected live storefront: %+v", got.Storefront)
	}

	// Low-contrast valid hex live revision still loads.
	_, err = repo.DB.ExecContext(ctx, `
		INSERT INTO storefront_revisions (number, schema_version, config)
		VALUES (3, 1, '{"schema_version":1,"theme":{"primary":"#ffff00"},"seo":{}}');
		UPDATE storefront_state SET live_number = 3 WHERE singleton;
	`)
	if err != nil {
		t.Fatalf("seed low contrast: %v", err)
	}
	got, err = repo.Get(ctx)
	if err != nil {
		t.Fatalf("low contrast live site: %v", err)
	}
	if got.Storefront.Theme["primary"] != "#ffff00" {
		t.Fatalf("low contrast primary = %q, want #ffff00", got.Storefront.Theme["primary"])
	}
}
