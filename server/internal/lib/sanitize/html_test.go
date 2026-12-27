package sanitize

import (
	"strings"
	"testing"
)

func TestHTML(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{"empty string", "", ""},
		{"whitespace only", "   \n\t  ", ""},
		{"empty tags collapse", "<p><br></p><p>   </p>", ""},
		{
			"keeps safe formatting",
			"<h3>Rundown</h3><p>Acara dimulai <strong>tepat</strong> <em>waktu</em>.</p><ul><li>Sesi 1</li><li>Sesi 2</li></ul>",
			"<h3>Rundown</h3><p>Acara dimulai <strong>tepat</strong> <em>waktu</em>.</p><ul><li>Sesi 1</li><li>Sesi 2</li></ul>",
		},
		{
			"strips script and style subtrees",
			`<p>Halo</p><script>alert("xss")</script><style>body{display:none}</style><p>Jamaah</p>`,
			`<p>Halo</p><p>Jamaah</p>`,
		},
		{
			"strips iframe svg object embed",
			`<iframe src="https://evil.example">fallback</iframe><svg><script>alert(1)</script></svg><p>Aman</p>`,
			`<p>Aman</p>`,
		},
		{
			"strips event handlers and inline styles",
			`<p onclick="alert(1)" style="color:red" class="big">Teks</p>`,
			`<p>Teks</p>`,
		},
		{
			"unwraps unknown tags keeping escaped text",
			`<div class="x">Halo <font color="red">&lt;dunia&gt;</font></div>`,
			`Halo &lt;dunia&gt;`,
		},
		{
			"allows safe https and mailto links with rel",
			`<a href="https://example.com/info" onclick="evil()">Info</a> <a href="mailto:panitia@example.com">Email</a>`,
			`<a href="https://example.com/info" target="_blank" rel="noopener noreferrer">Info</a> <a href="mailto:panitia@example.com" target="_blank" rel="noopener noreferrer">Email</a>`,
		},
		{
			"blocks javascript data and protocol-relative links",
			`<a href="javascript:alert(1)">JS</a> <a href="data:text/html,<script>alert(1)</script>">Data</a> <a href="//evil.example">Proto</a>`,
			`<a>JS</a> <a>Data</a> <a>Proto</a>`,
		},
		{
			"balances unclosed tags",
			`<p><strong>Tebal <em>miring`,
			`<p><strong>Tebal <em>miring</em></strong></p>`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := HTML(tc.input)
			if got != tc.want {
				t.Fatalf("HTML() =\n  %q\nwant\n  %q", got, tc.want)
			}
			if strings.Contains(strings.ToLower(got), "<script") || strings.Contains(strings.ToLower(got), "onclick") || strings.Contains(strings.ToLower(got), "javascript:") {
				t.Fatalf("unsafe output leaked: %q", got)
			}
		})
	}
}
