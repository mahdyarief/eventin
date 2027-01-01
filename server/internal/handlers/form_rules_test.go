package handlers

import (
	"testing"

	"eventin/internal/models"
)

func floatPtr(v float64) *float64 { return &v }

func TestValidateFieldsAllTypesAndRules(t *testing.T) {
	fields := []models.EventFormField{
		{FieldKey: "domisili", Label: "Domisili", FieldType: models.FormFieldText},
		{FieldKey: "kontak_cadangan", Label: "Email cadangan", FieldType: models.FormFieldEmail},
		{FieldKey: "no_darurat", Label: "No darurat", FieldType: models.FormFieldPhone},
		{FieldKey: "catatan", Label: "Catatan", FieldType: models.FormFieldTextarea},
		{FieldKey: "area", Label: "Pilihan area", FieldType: models.FormFieldRadio, Options: []string{"Ikhwan", "Akhwat"}},
		{FieldKey: "sesi", Label: "Sesi", FieldType: models.FormFieldSelect, Options: []string{"Pagi", "Sore"}},
		{FieldKey: "kebutuhan", Label: "Kebutuhan", FieldType: models.FormFieldCheckbox, Options: []string{"Konsumsi", "Parkir"}},
		{FieldKey: "bawa_anak", Label: "Membawa anak?", FieldType: models.FormFieldYesNo, Required: true},
		{
			FieldKey:    "jumlah_anak",
			Label:       "Jumlah anak",
			FieldType:   models.FormFieldNumber,
			Required:    true,
			ShowIf:      &models.FormCondition{FieldKey: "bawa_anak", Operator: models.ConditionEq, Value: "yes"},
			Eligibility: &models.FormEligibility{Operator: models.EligibilityMin, Number: floatPtr(1), Message: "Minimal 1 anak."},
		},
	}

	got, err := ValidateFields(fields)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != len(fields) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(fields))
	}
	for i, f := range got {
		if f.SortOrder != i {
			t.Fatalf("field %s sort_order = %d, want %d", f.FieldKey, f.SortOrder, i)
		}
	}
}

func TestValidateFieldsRejectsInvalidDefinitions(t *testing.T) {
	cases := []struct {
		name   string
		fields []models.EventFormField
	}{
		{
			name:   "invalid key",
			fields: []models.EventFormField{{FieldKey: "Bad-Key", Label: "X", FieldType: models.FormFieldText}},
		},
		{
			name: "duplicate key",
			fields: []models.EventFormField{
				{FieldKey: "domisili", Label: "A", FieldType: models.FormFieldText},
				{FieldKey: "domisili", Label: "B", FieldType: models.FormFieldText},
			},
		},
		{
			name:   "missing options for select",
			fields: []models.EventFormField{{FieldKey: "area", Label: "Area", FieldType: models.FormFieldSelect}},
		},
		{
			name: "self condition",
			fields: []models.EventFormField{{
				FieldKey:  "area",
				Label:     "Area",
				FieldType: models.FormFieldText,
				ShowIf:    &models.FormCondition{FieldKey: "area", Operator: models.ConditionNotEmpty},
			}},
		},
		{
			name: "cycle condition",
			fields: []models.EventFormField{
				{FieldKey: "a", Label: "A", FieldType: models.FormFieldText, ShowIf: &models.FormCondition{FieldKey: "b", Operator: models.ConditionNotEmpty}},
				{FieldKey: "b", Label: "B", FieldType: models.FormFieldText, ShowIf: &models.FormCondition{FieldKey: "a", Operator: models.ConditionNotEmpty}},
			},
		},
		{
			name: "min eligibility on text field",
			fields: []models.EventFormField{{
				FieldKey:    "nama_anak",
				Label:       "Nama anak",
				FieldType:   models.FormFieldText,
				Eligibility: &models.FormEligibility{Operator: models.EligibilityMin, Number: floatPtr(1)},
			}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ValidateFields(tc.fields); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestValidateAnswersConditionalRequiredAndEligibility(t *testing.T) {
	fields := []models.EventFormField{
		{FieldKey: "bawa_anak", Label: "Membawa anak?", FieldType: models.FormFieldYesNo, Required: true},
		{
			FieldKey:  "jumlah_anak",
			Label:     "Jumlah anak",
			FieldType: models.FormFieldNumber,
			Required:  true,
			ShowIf:    &models.FormCondition{FieldKey: "bawa_anak", Operator: models.ConditionEq, Value: "yes"},
		},
		{
			FieldKey:    "usia",
			Label:       "Usia",
			FieldType:   models.FormFieldNumber,
			Required:    true,
			Eligibility: &models.FormEligibility{Operator: models.EligibilityMin, Number: floatPtr(17), Message: "Minimal berusia 17 tahun."},
		},
		{
			FieldKey:  "kebutuhan",
			Label:     "Kebutuhan",
			FieldType: models.FormFieldCheckbox,
			Options:   []string{"Konsumsi", "Parkir"},
		},
	}

	// Hidden required field is NOT required and NOT saved.
	got, err := ValidateAnswers(fields, map[string]any{
		"bawa_anak":   "no",
		"jumlah_anak": "",
		"usia":        "25",
		"kebutuhan":   []any{"Konsumsi", "Konsumsi"},
		"unknown":     "dropped",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got["bawa_anak"] != "no" {
		t.Fatalf("bawa_anak = %v, want no", got["bawa_anak"])
	}
	if _, exists := got["jumlah_anak"]; exists {
		t.Fatalf("hidden field jumlah_anak should not be stored")
	}
	if _, exists := got["unknown"]; exists {
		t.Fatalf("unknown field should not be stored")
	}
	if got["usia"] != float64(25) {
		t.Fatalf("usia = %v, want 25", got["usia"])
	}
	needs, ok := got["kebutuhan"].([]string)
	if !ok || len(needs) != 1 || needs[0] != "Konsumsi" {
		t.Fatalf("kebutuhan = %#v, want [Konsumsi]", got["kebutuhan"])
	}

	// Visible required field IS required.
	if _, err := ValidateAnswers(fields, map[string]any{"bawa_anak": "yes", "usia": 25}); err == nil {
		t.Fatalf("expected error when visible required field is missing")
	}

	// Eligibility rule failure returns custom message.
	_, err = ValidateAnswers(fields, map[string]any{"bawa_anak": "no", "usia": 12})
	if err == nil || err.Error() != "Minimal berusia 17 tahun." {
		t.Fatalf("expected eligibility error, got %v", err)
	}
}

func TestNumberRangeEligibility(t *testing.T) {
	age := models.EventFormField{
		FieldKey: "usia", Label: "Usia", FieldType: models.FormFieldNumber, Required: true,
		Eligibility: &models.FormEligibility{Operator: models.EligibilityBetween, Number: floatPtr(1), NumberMax: floatPtr(120)},
	}
	fields, err := ValidateFields([]models.EventFormField{age})
	if err != nil {
		t.Fatal(err)
	}
	for answer, ok := range map[any]bool{"1": true, "120": true, 30.0: true, "0": false, "-5": false, "121": false, "NaN": false} {
		if _, err := ValidateAnswers(fields, map[string]any{"usia": answer}); (err == nil) != ok {
			t.Errorf("age %v: ok=%v, err=%v", answer, ok, err)
		}
	}

	for name, rule := range map[string]models.FormEligibility{
		"missing maximum": {Operator: models.EligibilityBetween, Number: floatPtr(1)},
		"missing minimum": {Operator: models.EligibilityBetween, NumberMax: floatPtr(1)},
		"reversed limits": {Operator: models.EligibilityBetween, Number: floatPtr(9), NumberMax: floatPtr(1)},
	} {
		invalid := age
		invalid.Eligibility = &rule
		if _, err := ValidateFields([]models.EventFormField{invalid}); err == nil {
			t.Errorf("%s must be rejected", name)
		}
	}
}
