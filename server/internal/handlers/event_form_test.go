package handlers

import (
	"testing"

	"github.com/google/uuid"

	"eventin/internal/models"
)

func TestCloneFormFields(t *testing.T) {
	if got := cloneFormFields(nil); got != nil {
		t.Fatalf("expected nil for empty fields, got %+v", got)
	}

	min := float64(2)
	src := []models.EventFormField{
		{
			ID:          uuid.New(),
			EventID:     uuid.New(),
			FieldKey:    "area",
			Label:       "Pilihan area",
			FieldType:   models.FormFieldRadio,
			Required:    true,
			Options:     []string{"Ikhwan", "Akhwat"},
			ShowIf:      &models.FormCondition{FieldKey: "bawa_anak", Operator: models.ConditionEq, Value: "yes", Values: []string{"yes"}},
			Eligibility: &models.FormEligibility{Operator: models.EligibilityMin, Number: &min, Message: "Min 2"},
			SortOrder:   7,
		},
	}

	got := cloneFormFields(src)
	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1", len(got))
	}
	if got[0].ID != uuid.Nil || got[0].EventID != uuid.Nil {
		t.Fatalf("expected cleared IDs on clone: %+v", got[0])
	}
	if got[0].SortOrder != 0 {
		t.Fatalf("sort_order = %d, want 0", got[0].SortOrder)
	}

	got[0].Options[0] = "Changed"
	*got[0].Eligibility.Number = 99
	if src[0].Options[0] != "Ikhwan" || *src[0].Eligibility.Number != 2 {
		t.Fatalf("clone mutated source slice/pointer")
	}
}
