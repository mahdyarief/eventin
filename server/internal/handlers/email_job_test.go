package handlers

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestParseEmailJobHistoryQueryDefaults(t *testing.T) {
	filter, err := parseEmailJobHistoryQuery("", "", "", "", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filter.Limit != defaultEmailHistoryLimit || filter.Offset != 0 {
		t.Fatalf("expected default limit %d and offset 0, got %d/%d", defaultEmailHistoryLimit, filter.Limit, filter.Offset)
	}
	if filter.EventID != nil || filter.Status != "" || filter.Kind != "" || filter.Search != "" {
		t.Fatalf("expected empty filters, got %+v", filter)
	}
}

func TestParseEmailJobHistoryQueryValidFilters(t *testing.T) {
	eventID := uuid.New()
	filter, err := parseEmailJobHistoryQuery(" failed ", " reminder_h1 ", eventID.String(), "  jamaah@example.com  ", "50", "20")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if filter.Status != "failed" || filter.Kind != "reminder_h1" {
		t.Fatalf("unexpected status/kind: %+v", filter)
	}
	if filter.EventID == nil || *filter.EventID != eventID {
		t.Fatalf("expected event id %s, got %v", eventID, filter.EventID)
	}
	if filter.Search != "jamaah@example.com" || filter.Limit != 50 || filter.Offset != 20 {
		t.Fatalf("unexpected search/pagination: %+v", filter)
	}
}

func TestParseEmailJobHistoryQueryRejectsInvalid(t *testing.T) {
	cases := []struct {
		name   string
		status string
		kind   string
		event  string
		search string
		limit  string
		offset string
	}{
		{"invalid status", "queued", "", "", "", "", ""},
		{"invalid kind", "", "newsletter", "", "", "", ""},
		{"invalid event id", "", "", "not-a-uuid", "", "", ""},
		{"nil event id", "", "", uuid.Nil.String(), "", "", ""},
		{"search too long", "", "", "", strings.Repeat("a", maxEmailSearchLen+1), "", ""},
		{"limit zero", "", "", "", "", "0", ""},
		{"limit over max", "", "", "", "", "101", ""},
		{"limit non numeric", "", "", "", "", "abc", ""},
		{"negative offset", "", "", "", "", "", "-1"},
		{"offset non numeric", "", "", "", "", "", "xyz"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseEmailJobHistoryQuery(tc.status, tc.kind, tc.event, tc.search, tc.limit, tc.offset); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestValidEmailJobKindsMatchSchema(t *testing.T) {
	expected := []string{
		"ticket",
		"family_tickets",
		"recovery",
		"waitlist_offer",
		"rejection",
		"generic",
		"reminder_h1",
		"reminder_soon",
		"announcement",
	}
	if len(validEmailJobKinds) != len(expected) {
		t.Fatalf("expected %d valid kinds, got %d", len(expected), len(validEmailJobKinds))
	}
	for _, kind := range expected {
		if !validEmailJobKinds[kind] {
			t.Errorf("missing kind %q", kind)
		}
	}
}
