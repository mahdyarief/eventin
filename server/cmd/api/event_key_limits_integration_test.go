package main

import (
	"net/http"
	"strings"
	"testing"

	"eventin/internal/lib/permission"
	"eventin/internal/middlewares"
)

const (
	yearAfter9999 = "9999-12-31T23:59:59-23:59" // year 10000 in UTC
	yearBeforeAD  = "0000-01-01T00:00:00+23:59" // year -1 in UTC
	zeroUUID      = "00000000-0000-0000-0000-000000000000"
)

// testUnstorableValues sends values that once answered 500, one of them after
// storing a row that broke every list, through a key and through the panel.
func (e *eventKeyEnv) testUnstorableValues(t *testing.T) {
	session := []string{"Authorization", "Bearer " + e.superToken}
	id := insertMCPTestEvent(t, e.db, "Tanggal wajar", "published").String()
	path := "/api/v1/events/" + id
	before := e.column(t, id, "xmin")

	refuse := func(action string, status int, out map[string]any, wantMessage string) {
		t.Helper()
		if message, _ := out["message"].(string); status != http.StatusBadRequest || !strings.Contains(message, wantMessage) {
			t.Errorf("%s: %d %v, want 400 naming %q", action, status, out, wantMessage)
		}
	}
	for _, caller := range []struct {
		name   string
		header []string
	}{
		{"key", []string{middlewares.HeaderAPIKey, e.key(t, e.superID, permission.EventsEdit, permission.EventsEditPublished)}},
		{"panel", session},
	} {
		for _, tc := range []struct {
			field   string
			value   any
			message string
		}{
			{"starts_at", yearAfter9999, "Waktu mulai"},
			{"registration_opens_at", yearBeforeAD, "Waktu buka pendaftaran"},
			{"registration_closes_at", yearAfter9999, "Waktu tutup pendaftaran"},
			{"ikhwan_capacity", 3_000_000_000, "Kuota area"},
			{"akhwat_capacity", 3_000_000_000, "Kuota area"},
			{"speaker_id", zeroUUID, "Pemateri tidak ditemukan"},
			{"location_id", zeroUUID, "Lokasi tidak ditemukan"},
		} {
			status, out := e.patch(id, map[string]any{tc.field: tc.value, "enable_area_quota": true}, caller.header...)
			refuse(caller.name+" update "+tc.field, status, out, tc.message)
			body := newEventBody("nilai-tak-wajar")
			body[tc.field], body["enable_area_quota"] = tc.value, true
			status, out = e.call(e.server, http.MethodPost, "/api/v1/events", body, caller.header...)
			refuse(caller.name+" create "+tc.field, status, out, tc.message)
		}
	}

	status, out := e.call(e.server, http.MethodPost, path+"/duplicate", map[string]any{"registration_closes_at": yearAfter9999}, session...)
	refuse("duplicate", status, out, "Waktu tutup pendaftaran")
	status, out = e.call(e.server, http.MethodPost, path+"/sessions",
		map[string]any{"title": "Sesi", "starts_at": "2027-03-07T09:00:00+07:00", "ends_at": yearAfter9999}, session...)
	refuse("session", status, out, "Sesi: waktu selesai")

	if after := e.column(t, id, "xmin"); after != before {
		t.Error("a refused write changed the event")
	}
	for _, list := range []string{"/api/v1/manage/events", "/api/v1/events"} {
		if status, out := e.call(e.server, http.MethodGet, list, nil, session...); status != http.StatusOK {
			t.Errorf("%s: %d %v", list, status, out)
		}
	}
}

// testIdempotencyPerKey reuses one idempotency key across two API keys of the
// same creator; the weaker one must meet its own refusal.
func (e *eventKeyEnv) testIdempotencyPerKey(t *testing.T) {
	id := insertMCPTestEvent(t, e.db, "Idempoten", "published").String()
	const retry = "8e03978e-40d5-43e8-bc93-6894a57f9324"
	send := func(key string) int {
		status, _ := e.patch(id, map[string]any{"title": "Diubah"}, middlewares.HeaderAPIKey, key, middlewares.HeaderIdempotencyKey, retry)
		return status
	}
	full := e.key(t, e.superID, permission.EventsEdit, permission.EventsEditPublished)
	if status := send(full); status != http.StatusOK {
		t.Fatalf("full key: %d", status)
	}
	version := e.column(t, id, "xmin")
	if status := send(full); status != http.StatusOK || e.column(t, id, "xmin") != version {
		t.Errorf("retry: %d, want the stored answer without a second write", status)
	}
	if status := send(e.key(t, e.superID, permission.EventsEdit)); status != http.StatusForbidden {
		t.Errorf("draft key: %d, want 403", status)
	}
}
