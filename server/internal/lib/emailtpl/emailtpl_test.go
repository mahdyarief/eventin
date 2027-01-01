package emailtpl

import (
	"strings"
	"testing"
)

func TestValidateTemplateDefault(t *testing.T) {
	subj, body, err := ValidateTemplate(DefaultSubject, DefaultBodyHTML)
	if err != nil {
		t.Fatalf("expected default template to be valid, got error: %v", err)
	}
	if subj == "" || body == "" {
		t.Fatalf("expected non-empty validated template")
	}
}

func TestValidateTemplateRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name string
		subj string
		body string
	}{
		{"empty subject", "   ", "<p>Halo</p>"},
		{"empty body", "Subjek", "   "},
		{"script-only body", "Subjek", "<script>alert(1)</script>"},
		{"unknown placeholder in subject", "Tiket {{secret}}", "<p>Halo</p>"},
		{"unknown placeholder in body", "Tiket", "<p>Halo {{password}}</p>"},
		{"single-brace placeholder in subject", "Tiket {acara}", "<p>Halo</p>"},
		{"single-brace placeholder in body", "Tiket", "<p>Halo {nama}</p>"},
		{"null byte in subject", "Tiket\x00", "<p>Halo</p>"},
		{"null byte in body", "Tiket", "<p>Halo\x00</p>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := ValidateTemplate(tc.subj, tc.body); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestSanitizeHTMLStripsXSS(t *testing.T) {
	raw := `<p onclick="alert(1)">Assalamu'alaikum</p>
<script>alert('xss')</script>
<iframe src="https://evil.test"></iframe>
<svg onload="alert(2)"><circle /></svg>
<a href="javascript:alert(3)" onmouseover="alert(4)">Klik jahat</a>
<a href="{{ticket_url}}">Lihat Tiket</a>
<a href="https://eventin.id/info">Info Resmi</a>`

	got := SanitizeHTML(raw)

	for _, forbidden := range []string{"<script", "alert(", "<iframe", "<svg", "onclick", "onmouseover", "javascript:"} {
		if strings.Contains(strings.ToLower(got), forbidden) {
			t.Fatalf("sanitized HTML still contains %q: %s", forbidden, got)
		}
	}
	if !strings.Contains(got, `href="{{ticket_url}}"`) {
		t.Fatalf("expected {{ticket_url}} placeholder href to be preserved, got: %s", got)
	}
	if !strings.Contains(got, `href="https://eventin.id/info"`) {
		t.Fatalf("expected safe https link to be preserved, got: %s", got)
	}
}

func TestRenderDocumentEscapesPlaceholdersAndPreventsInjection(t *testing.T) {
	data := TemplateData{
		Name:             `<img src=x onerror=alert(1)> {{code}}`,
		Event:            "Kajian\r\nBcc: evil@example.com",
		Code:             "EVTN-1234",
		TicketURL:        "javascript:alert(9)",
		OrganizerAppName: "<b>Eventin</b>",
		OrganizerName:    `Masjid "Al-Ikhlas" <script>x</script>`,
		OrganizerContact: "admin@alikhlas.id",
	}

	rendered := RenderDocument("Tiket {{event}} untuk {{name}}", `<p>Halo {{name}}</p><p>Kode: {{code}}</p>`, data)

	if strings.ContainsAny(rendered.Subject, "\r\n") {
		t.Fatalf("subject must not contain CR/LF header injection: %q", rendered.Subject)
	}
	for _, forbidden := range []string{"<img", "<script", "javascript:", "<b>Eventin</b>"} {
		if strings.Contains(rendered.HTML, forbidden) {
			t.Fatalf("rendered HTML contains unescaped payload %q: %s", forbidden, rendered.HTML)
		}
	}
	if !strings.Contains(rendered.HTML, "&lt;img src=x onerror=alert(1)&gt;") {
		t.Fatalf("expected escaped name in HTML, got: %s", rendered.HTML)
	}
	// Single-pass substitution must not expand {{code}} injected via Name.
	if !strings.Contains(rendered.HTML, "Halo &lt;img src=x onerror=alert(1)&gt; {{code}}") {
		t.Fatalf("expected literal {{code}} inside Name not to be re-expanded, got: %s", rendered.HTML)
	}
	if strings.Contains(rendered.HTML, "Buka Tiket Pribadi") {
		t.Fatalf("unsafe javascript: ticket_url must not render CTA button")
	}
	if !strings.Contains(rendered.HTML, "Masjid &#34;Al-Ikhlas&#34;") {
		t.Fatalf("expected escaped organizer branding in HTML, got: %s", rendered.HTML)
	}
}
