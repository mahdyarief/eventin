package repositories

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestConfirmsEmail(t *testing.T) {
	cases := []struct {
		account, typed string
		want           bool
	}{
		{"jamaah@example.com", "jamaah@example.com", true},
		{"Jamaah@Example.com", "  jamaah@example.COM ", true},
		{"jamaah@example.com", "other@example.com", false},
		{"jamaah@example.com", "", false},
		{"", "  ", false},
	}
	for _, c := range cases {
		if got := confirmsEmail(c.account, c.typed); got != c.want {
			t.Errorf("confirmsEmail(%q, %q) = %v, want %v", c.account, c.typed, got, c.want)
		}
	}
}

func TestAnonymizedEmailIsUniqueAndUndeliverable(t *testing.T) {
	a, b := anonymizedEmail(uuid.New()), anonymizedEmail(uuid.New())
	if a == b {
		t.Fatalf("two accounts share %q", a)
	}
	if !strings.HasSuffix(a, "@deleted.invalid") || len(a) > 254 {
		t.Fatalf("anonymized email %q", a)
	}
}
