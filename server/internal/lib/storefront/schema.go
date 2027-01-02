package storefront

import "encoding/json"

// JSONSchema returns the Draft 2020-12 JSON Schema for Config version 1,
// derived directly from tokens.json.
func JSONSchema() json.RawMessage {
	themeProps := make(map[string]any, len(spec.Tokens))
	for _, tok := range spec.Tokens {
		themeProps[tok.Name] = map[string]string{"$ref": "#/$defs/hex"}
	}
	schema := map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"schema_version", "theme", "seo"},
		"properties": map[string]any{
			"schema_version": map[string]any{"const": SchemaVersion},
			"theme": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"properties":           themeProps,
			},
			"seo": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"properties": map[string]any{
					"title":       map[string]any{"type": "string", "minLength": 1, "maxLength": maxSEOTitleRunes},
					"description": map[string]any{"type": "string", "minLength": 1, "maxLength": maxSEODescriptionRunes},
				},
			},
		},
		"$defs": map[string]any{
			"hex": map[string]any{
				"type":    "string",
				"pattern": `^#[0-9a-fA-F]{6}$`,
			},
		},
	}
	raw, err := json.Marshal(schema)
	if err != nil {
		panic("storefront: failed to marshal JSON schema: " + err.Error())
	}
	return raw
}
