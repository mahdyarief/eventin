package main

import (
	"database/sql"
	"strings"
	"testing"

	"eventin/internal/app"
	"eventin/internal/lib"
	"eventin/internal/lib/permission"
)

// testEventKeyPermissionMigration runs 000042 down and up on a database that
// already holds roles and keys.
func testEventKeyPermissionMigration(t *testing.T, application *app.Application, db *sql.DB) {
	t.Helper()
	migrateDB, err := lib.OpenDB(application.Config.DB.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer migrateDB.Close()
	mig, err := lib.NewMigrator(migrateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer mig.Close()

	holders := func(perm string) string {
		t.Helper()
		var roles string
		if err := db.QueryRowContext(t.Context(), `SELECT coalesce(string_agg(role_id::text, ',' ORDER BY role_id), '') FROM role_permissions WHERE permission_key = $1`, perm).Scan(&roles); err != nil {
			t.Fatal(err)
		}
		return roles
	}
	keyScopes := func() string {
		t.Helper()
		var scopes string
		if err := db.QueryRowContext(t.Context(), `SELECT string_agg(id::text || scopes::text || coalesce(revoked_at::text, ''), ';' ORDER BY id) FROM api_keys`).Scan(&scopes); err != nil {
			t.Fatal(err)
		}
		return scopes
	}

	editors, keys := holders(permission.EventsEdit), keyScopes()
	if !strings.Contains(editors, permission.RoleAdminID.String()) {
		t.Fatalf("admin does not hold events.edit: %s", editors)
	}
	if err := mig.Migrate(41); err != nil {
		t.Fatalf("down: %v", err)
	}
	if got := holders(permission.EventsEditPublished); got != "" || holders(permission.EventsEdit) != editors {
		t.Errorf("after down: new right held by %q, events.edit by %q", got, holders(permission.EventsEdit))
	}
	if err := mig.Migrate(42); err != nil {
		t.Fatalf("up: %v", err)
	}
	if got := holders(permission.EventsEditPublished); got != editors {
		t.Errorf("after up: new right held by %q, want every events.edit role %q", got, editors)
	}
	if got := keyScopes(); got != keys {
		t.Errorf("keys changed from %s to %s", keys, got)
	}
	if err := application.Repositories.Access.SyncCatalog(t.Context()); err != nil {
		t.Fatalf("sync catalog: %v", err)
	}
}
