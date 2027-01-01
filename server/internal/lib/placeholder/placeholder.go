// Package placeholder checks the {{key}} variables organizers write in message templates.
package placeholder

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	doubleBraces = regexp.MustCompile(`\{\{([^}]*)\}\}`)
	singleBraces = regexp.MustCompile(`\{\s*[a-zA-Z0-9_]+\s*\}`)
)

// Validate rejects unknown {{key}} variables and single-brace ones such as
// {nama}, which rendering would send to attendees as literal text.
func Validate(input string, allowed map[string]bool) error {
	for _, match := range doubleBraces.FindAllStringSubmatch(input, -1) {
		if key := strings.TrimSpace(match[1]); !allowed[key] {
			return fmt.Errorf("placeholder {{%s}} tidak dikenali", key)
		}
	}
	if raw := singleBraces.FindString(doubleBraces.ReplaceAllString(input, " ")); raw != "" {
		return fmt.Errorf("placeholder %s tidak dikenali; gunakan kurung kurawal ganda, misalnya {{name}}", raw)
	}
	return nil
}
