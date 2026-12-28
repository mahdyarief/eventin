package dtos

import (
	"encoding/json"
	"testing"

	"eventin/internal/models"
)

// forbiddenPublicKeys are operational fields that must never reach the storefront.
var forbiddenPublicKeys = []string{
	"consumption_enabled", "consumption_portions_per_person", "consumption_field_key", "consumption_note",
	"pending_approvals", "checked_in", "page_views", "conversion_rate", "role",
	"ticket_holder_info", "allow_reentry", "speaker_id", "location_id",
}

var requiredPublicKeys = []string{
	"id", "slug", "title", "speaker", "location", "banner_url", "theme_color", "cta_text", "status",
	"starts_at", "timezone", "registration_opens_at", "registration_closes_at", "capacity", "registered",
	"waitlist_offered", "waitlist_waiting", "require_approval", "allow_family_registration",
	"max_tickets_per_contact", "is_series", "series", "extra_links", "description_html",
}

func operationalEvent() models.Event {
	return models.Event{
		Slug: "kajian-ahad", Title: "Kajian Ahad", Status: models.EventStatusPublished,
		ConsumptionEnabled: true, ConsumptionPortionsPerPerson: 2, ConsumptionFieldKey: "menu",
		ConsumptionNote: "Catatan internal panitia", PendingApprovals: 4, CheckedIn: 12,
		PageViews: 900, ConversionRate: 0.4, Role: "manager", TicketHolderInfo: "Masuk pintu timur",
		AllowReentry: true, IsSeries: true,
		Series: &models.PublicEventSeries{Slug: "tafsir", Title: "Tafsir", Position: 2},
	}
}

func publicJSONKeys(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var keys map[string]any
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return keys
}

func assertPublicContract(t *testing.T, keys map[string]any) {
	t.Helper()
	for _, key := range forbiddenPublicKeys {
		if _, ok := keys[key]; ok {
			t.Errorf("public JSON leaks %q", key)
		}
	}
	for _, key := range requiredPublicKeys {
		if _, ok := keys[key]; !ok {
			t.Errorf("public JSON misses %q", key)
		}
	}
}

func TestPublicEventDetailOmitsOperationalFields(t *testing.T) {
	assertPublicContract(t, publicJSONKeys(t, NewPublicEvent(operationalEvent())))
}

func TestPublicEventListOmitsOperationalFields(t *testing.T) {
	raw, err := json.Marshal(NewPublicEvents([]models.Event{operationalEvent()}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var items []map[string]any
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	assertPublicContract(t, items[0])
}

func TestPublicEventExtraLinksNeverNull(t *testing.T) {
	links, ok := publicJSONKeys(t, NewPublicEvent(models.Event{}))["extra_links"].([]any)
	if !ok || len(links) != 0 {
		t.Fatalf("extra_links = %#v, want empty array", links)
	}
}
