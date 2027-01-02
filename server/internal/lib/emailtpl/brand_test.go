package emailtpl

import (
	"strings"
	"testing"

	"eventin/internal/lib/constant"
)

func TestBrandedLayout(t *testing.T) {
	const nameLine = `<div style="font-size:12px;letter-spacing:0.06em;text-transform:uppercase;opacity:0.85;">`
	site := TemplateData{OrganizerAppName: "Kajian <Uji>", OrganizerName: "Panitia Uji"}
	withLogo := site
	withLogo.LogoURL = "https://situs.example/logo"
	for _, tc := range []struct {
		name         string
		site         TemplateData
		want, reject []string
	}{
		{"no identity", TemplateData{}, []string{nameLine + constant.UnnamedOrganizer + "</div>"}, []string{"Eventin", "<img"}},
		{"no logo keeps the name line", site, []string{nameLine + "Kajian &lt;Uji&gt;</div>", "<strong>Panitia Uji</strong>"}, []string{"<img"}},
		{"logo carries the name", withLogo, []string{
			`<img src="https://situs.example/logo" alt="Kajian &lt;Uji&gt;"`, ">Panitia Uji</div>",
		}, []string{nameLine}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := WrapBrandedHTML("Judul", "<p>Isi</p>", tc.site)
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in %s", want, got)
				}
			}
			for _, reject := range tc.reject {
				if strings.Contains(got, reject) {
					t.Errorf("unexpected %q in %s", reject, got)
				}
			}
		})
	}
}
