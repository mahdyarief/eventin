package emailtpl

import (
	"cmp"
	"fmt"
	"html"
	"strings"

	"eventin/internal/lib/constant"
)

func siteNames(data TemplateData) (appName, orgName string) {
	appName = cmp.Or(strings.TrimSpace(data.OrganizerAppName), constant.UnnamedOrganizer)
	return appName, cmp.Or(strings.TrimSpace(data.OrganizerName), appName)
}

// SentBy is the closing line of an email's plain text.
func SentBy(data TemplateData) string {
	_, orgName := siteNames(data)
	return "Email ini dikirim oleh " + orgName + "."
}

// brandLine is the first header line: the site name, or the logo with that
// name as its alternative text. The logo sits on white because it is drawn for
// light backgrounds. Outlook ignores the CSS limits and uses the height.
func brandLine(data TemplateData) string {
	appName, _ := siteNames(data)
	name := html.EscapeString(appName)
	logo := safeURL(data.LogoURL)
	if logo == "" {
		return fmt.Sprintf(`<div style="font-size:12px;letter-spacing:0.06em;text-transform:uppercase;opacity:0.85;">%s</div>`, name)
	}
	return fmt.Sprintf(
		`<div style="display:inline-block;background:#ffffff;color:#18181b;border-radius:8px;padding:8px 12px;margin-bottom:8px;font-size:14px;font-weight:600;"><img src="%s" alt="%s" height="40" style="display:block;height:auto;width:auto;max-height:40px;max-width:200px;border:0;" /></div>`,
		html.EscapeString(logo), name,
	)
}
