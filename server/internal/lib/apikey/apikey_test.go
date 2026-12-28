package apikey

import (
	"strings"
	"testing"
)

func TestGenerateHashesAndVerifies(t *testing.T) {
	g, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(g.Raw, Prefix) || !WellFormed(g.Raw) {
		t.Fatalf("raw key %q is not well formed", g.Raw)
	}
	if !strings.HasPrefix(g.Raw, g.Prefix) || len(g.Prefix) != displayLen {
		t.Fatalf("prefix %q does not match raw key", g.Prefix)
	}
	if g.Hash != Hash(g.Raw) || len(g.Hash) != 64 {
		t.Fatalf("stored hash %q does not verify the raw key", g.Hash)
	}
	if strings.Contains(g.Hash, g.Raw) {
		t.Fatal("hash must not contain the raw key")
	}
	other, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	if other.Raw == g.Raw || other.Hash == g.Hash {
		t.Fatal("two keys must differ")
	}
	if Hash(g.Raw+"x") == g.Hash {
		t.Fatal("a different key must not verify")
	}
}

func TestWellFormedRejectsGarbage(t *testing.T) {
	for _, raw := range []string{"", "evk_", "abc", "evk_short", strings.Repeat("a", 47)} {
		if WellFormed(raw) {
			t.Errorf("WellFormed(%q) = true", raw)
		}
	}
}
