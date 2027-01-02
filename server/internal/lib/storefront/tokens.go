package storefront

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed tokens.json
var rawTokens []byte

type tokenSpec struct {
	Tokens   []tokenDef           `json:"tokens"`
	Derived  []derivedDef         `json:"derived"`
	CSSOrder []string             `json:"css_order"`
	Status   map[string]string    `json:"status"`
	Groups   map[string]groupRule `json:"groups"`
	Contrast []contrastRule       `json:"contrast"`
	byName   map[string]tokenDef
}

type tokenDef struct {
	Name    string `json:"name"`
	Default string `json:"default"`
	Group   string `json:"group"`
}

type derivedDef struct {
	Name  string `json:"name"`
	From  string `json:"from,omitempty"`
	Value string `json:"value,omitempty"`
}

type groupRule struct {
	MinL float64 `json:"min_l,omitempty"`
	MaxL float64 `json:"max_l,omitempty"`
	MaxC float64 `json:"max_c,omitempty"`
}

type contrastRule struct {
	Foreground string  `json:"foreground"`
	Background string  `json:"background"`
	Min        float64 `json:"min"`
	FgAlpha    float64 `json:"fg_alpha,omitempty"`
	BgAlpha    float64 `json:"bg_alpha,omitempty"`
	BgUnder    string  `json:"bg_under,omitempty"`
	Blame      string  `json:"blame"`
}

var spec = mustLoadSpec()

func mustLoadSpec() tokenSpec {
	var s tokenSpec
	if err := json.Unmarshal(rawTokens, &s); err != nil {
		panic(fmt.Sprintf("storefront: invalid embedded tokens.json: %v", err))
	}
	s.byName = make(map[string]tokenDef, len(s.Tokens))
	for _, tok := range s.Tokens {
		s.byName[tok.Name] = tok
	}
	return s
}

func isEditableToken(name string) bool {
	_, ok := spec.byName[name]
	return ok
}
