package web

import (
	"strings"
	"testing"
)

func TestShareImage(t *testing.T) {
	t.Parallel()
	const (
		origin = "https://situs.example"
		media  = origin + "/api/v1/media/site/"
	)
	logo, hero := logoID+".png", iconID+".jpg"
	for _, tc := range []struct {
		name, want, card string
		site             Site
	}{
		{"nothing set", origin + "/mosque.webp", "summary_large_image", Site{}},
		{"hero", media + hero, "summary_large_image", Site{HeroFile: hero, LogoFile: logo}},
		{"logo only", media + logoID + "-512.png", "summary", Site{LogoFile: logo}},
		{"hidden hero with a logo", media + logoID + "-512.png", "summary", Site{HeroFile: hero, HeroHidden: true, LogoFile: logo}},
		{"hidden hero without a logo", "", "summary", Site{HeroHidden: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resolver := metaResolver{origin: origin}
			tags := headTags(resolver.generic(tc.site, 200))
			assertContains(t, tags, `<meta name="twitter:card" content="`+tc.card+`">`)
			if tc.want == "" {
				if strings.Contains(tags, "og:image") {
					t.Fatalf("unexpected image: %s", tags)
				}
				return
			}
			assertContains(t, tags, `<meta property="og:image" content="`+tc.want+`">`)
		})
	}
}
