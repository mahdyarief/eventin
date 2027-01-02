package storefront

// Error codes emitted in Issue.Code by ValidationError.
const (
	CodeContrast                 = "contrast"
	CodeNotPastel                = "not_pastel"
	CodeUnknownField             = "unknown_field"
	CodeInvalidHex               = "invalid_hex"
	CodeTooLong                  = "too_long"
	CodeNotSolid                 = "not_solid"
	CodeSurfaceTooDark           = "surface_too_dark"
	CodeUnsupportedSchemaVersion = "unsupported_schema_version"

	// Additional structural and format codes accepted by the coordinator for PR 1.3.
	CodeInvalidType       = "invalid_type"
	CodeInvalidText       = "invalid_text"
	CodeInvalidJSON       = "invalid_json"
	CodeDuplicateKey      = "duplicate_key"
	CodeTrailingData      = "trailing_data"
	CodeUnsupportedFormat = "unsupported_format"
)
