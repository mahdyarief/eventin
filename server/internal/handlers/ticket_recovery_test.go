package handlers

import (
	"testing"

	"github.com/google/uuid"

	"eventin/internal/lib/apperr"
)

func TestParseOptionalRegistrationID(t *testing.T) {
	t.Run("empty returns nil uuid", func(t *testing.T) {
		id, err := parseOptionalRegistrationID("   ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if id != uuid.Nil {
			t.Fatalf("expected uuid.Nil, got %v", id)
		}
	})

	t.Run("valid uuid parses", func(t *testing.T) {
		want := uuid.New()
		got, err := parseOptionalRegistrationID(" " + want.String() + " ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("nil uuid rejected", func(t *testing.T) {
		_, err := parseOptionalRegistrationID(uuid.Nil.String())
		if err == nil {
			t.Fatal("expected error for nil uuid")
		}
		if status, _ := apperr.From(err); status != 400 {
			t.Fatalf("expected 400, got %d", status)
		}
	})

	t.Run("invalid uuid rejected", func(t *testing.T) {
		_, err := parseOptionalRegistrationID("bukan-uuid")
		if err == nil {
			t.Fatal("expected error for invalid uuid")
		}
		if status, _ := apperr.From(err); status != 400 {
			t.Fatalf("expected 400, got %d", status)
		}
	})
}
