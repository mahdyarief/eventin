package handlers

import (
	"strings"
	"testing"

	"eventin/internal/models"
)

func TestNormalizeEventInfoKeepsOrganizerTextVerbatim(t *testing.T) {
	e := models.Event{Subtitle: " MENYAMBUT RAMADAN DENGAN ILMU ", HijriDate: "30 Rajab 1447 H", EndTimeLabel: "Dzuhur"}
	if err := normalizeEventInfo(&e); err != nil {
		t.Fatal(err)
	}
	if e.Subtitle != "MENYAMBUT RAMADAN DENGAN ILMU" || e.HijriDate != "30 Rajab 1447 H" || e.EndTimeLabel != "Dzuhur" {
		t.Fatalf("unexpected normalization: %+v", e)
	}
	e.OrganizerName = strings.Repeat("a", maxEventInfoRunes+1)
	if err := normalizeEventInfo(&e); err == nil {
		t.Fatal("expected over-long organizer name to be rejected")
	}
}

func TestCheckRequiredPhone(t *testing.T) {
	required := models.Event{RequirePhone: true}
	cases := []struct {
		phone string
		ok    bool
	}{
		{"0812-3456-7890", true},
		{"+62 812 3456 7890", true},
		{"", false},
		{"12345", false},
		{"nomor saya", false},
		{"08123456789012345678", false},
	}
	for _, c := range cases {
		if err := checkRequiredPhone(required, c.phone); (err == nil) != c.ok {
			t.Errorf("phone %q: ok=%v, err=%v", c.phone, c.ok, err)
		}
	}
	if err := checkRequiredPhone(models.Event{}, ""); err != nil {
		t.Errorf("optional phone must stay optional: %v", err)
	}
}

// A statement the registrant must tick is a required single-option checkbox.
func TestRequiredStatementCheckboxMustBeTicked(t *testing.T) {
	const agree = "Ya, saya bersedia"
	fields := []models.EventFormField{{
		FieldKey: "pernyataan_1", Label: "Bersedia mengikuti seluruh rangkaian dauroh.",
		FieldType: models.FormFieldCheckbox, Required: true, Options: []string{agree},
	}}
	for _, unticked := range []map[string]any{{}, {"pernyataan_1": []any{}}, {"pernyataan_1": false}} {
		if _, err := ValidateAnswers(fields, unticked); err == nil {
			t.Errorf("unticked statement %v must be rejected", unticked)
		}
	}
	if _, err := ValidateAnswers(fields, map[string]any{"pernyataan_1": []any{agree}}); err != nil {
		t.Errorf("ticked statement rejected: %v", err)
	}
}
