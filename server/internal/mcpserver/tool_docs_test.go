package mcpserver_test

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The guide and the in-app feature list are written by hand, so a new tool
// fails here until both mention it.
func TestDocumentedToolsMatchTheServer(t *testing.T) {
	listed, err := newStorefrontTestClient(t, &fakeCaller{}, testAPIKey, true).ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	registered := make([]string, 0, len(listed.Tools))
	for _, tool := range listed.Tools {
		registered = append(registered, tool.Name)
	}
	slices.Sort(registered)

	_, section, found := strings.Cut(readRepoFile(t, "docs/agent-mcp.md"), "\n## 3. Daftar Tool MCP\n")
	if !found {
		t.Fatal("docs/agent-mcp.md has no tool list section")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	var documented []string
	for _, row := range regexp.MustCompile("(?m)^\\| `([a-z_]+)` \\|").FindAllStringSubmatch(section, -1) {
		documented = append(documented, row[1])
	}
	slices.Sort(documented)
	if !slices.Equal(documented, registered) {
		t.Errorf("docs/agent-mcp.md lists %v, server has %v", documented, registered)
	}
	if want := fmt.Sprintf("(%d tool:", len(registered)); !strings.Contains(readRepoFile(t, "web/src/data/feature-docs.ts"), want) {
		t.Errorf("feature-docs.ts lacks %q", want)
	}
}

func readRepoFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile("../../../" + path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
