package whatsapp

import (
	"net/url"
	"strings"
	"testing"
)

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "local 08 prefix", raw: "081234567890", want: "6281234567890"},
		{name: "formatted with spaces and dashes", raw: "0812-3456 7890", want: "6281234567890"},
		{name: "plus 628 prefix", raw: "+62 812-3456-7890", want: "6281234567890"},
		{name: "already 628 prefix", raw: "6281234567890", want: "6281234567890"},
		{name: "double zero 0062 prefix", raw: "006281234567890", want: "6281234567890"},
		{name: "620 typo normalized", raw: "62081234567890", want: "6281234567890"},
		{name: "missing leading zero", raw: "81234567890", want: "6281234567890"},
		{name: "empty string", raw: "", want: ""},
		{name: "non-digit only", raw: " - () ", want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizePhone(tc.raw); got != tc.want {
				t.Fatalf("NormalizePhone(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestValidateTemplate(t *testing.T) {
	if _, err := ValidateTemplate(DefaultTemplate); err != nil {
		t.Fatalf("expected DefaultTemplate to be valid, got: %v", err)
	}

	if _, err := ValidateTemplate("   \n  "); err == nil {
		t.Fatal("expected empty template to fail")
	}

	if _, err := ValidateTemplate("Halo {{name}}\x00"); err == nil {
		t.Fatal("expected null byte to fail")
	}

	if _, err := ValidateTemplate("Halo {{unknown_key}}"); err == nil {
		t.Fatal("expected unknown placeholder to fail")
	}

	if _, err := ValidateTemplate("Halo {nama}"); err == nil {
		t.Fatal("expected single-brace placeholder to fail")
	}

	tooLong := strings.Repeat("a", MaxTemplateRunes+1)
	if _, err := ValidateTemplate(tooLong); err == nil {
		t.Fatal("expected oversized template to fail")
	}

	trimmed, err := ValidateTemplate("  Halo {{name}}  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if trimmed != "Halo {{name}}" {
		t.Fatalf("expected trimmed body, got %q", trimmed)
	}
}

func TestRenderTemplateSinglePassSafe(t *testing.T) {
	tmpl := "Halo {{name}} | {{event}} | {{time}} | {{location}} | {{price}} | {{session}} | {{gate}} | {{code}} | {{ticket_url}}"
	data := TemplateData{
		Name:      "{{code}} Budi",
		Event:     "Kajian Ahad",
		Time:      "27 Des 2026 09.00 WIB",
		Location:  "Masjid Al-Ikhlas",
		Price:     "Rp50.000",
		Session:   "Sesi 1",
		Gate:      "Gerbang A",
		Code:      "SECRET-123",
		TicketURL: "https://example.com/e/kajian#ticket=xyz",
	}

	got := RenderTemplate(tmpl, data)
	want := "Halo {{code}} Budi | Kajian Ahad | 27 Des 2026 09.00 WIB | Masjid Al-Ikhlas | Rp50.000 | Sesi 1 | Gerbang A | SECRET-123 | https://example.com/e/kajian#ticket=xyz"
	if got != want {
		t.Fatalf("RenderTemplate mismatch:\ngot:  %q\nwant: %q", got, want)
	}
}

func TestBuildShareURL(t *testing.T) {
	msg := "Halo Budi\nTiket: EVTN-1234 & cek lokasi"
	got := BuildShareURL("0812-3456-7890", msg)
	prefix := "https://wa.me/6281234567890?text="
	if !strings.HasPrefix(got, prefix) {
		t.Fatalf("expected prefix %q, got %q", prefix, got)
	}
	parsed, err := url.QueryUnescape(strings.TrimPrefix(got, prefix))
	if err != nil {
		t.Fatalf("invalid query encoding: %v", err)
	}
	if parsed != msg {
		t.Fatalf("decoded message mismatch: got %q, want %q", parsed, msg)
	}

	noPhone := BuildShareURL("", "Halo")
	if noPhone != "https://wa.me/?text=Halo" {
		t.Fatalf("unexpected no-phone share URL: %q", noPhone)
	}
}
