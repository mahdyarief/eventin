package models

import "github.com/google/uuid"

const (
	FormFieldText     = "text"
	FormFieldEmail    = "email"
	FormFieldPhone    = "phone"
	FormFieldNumber   = "number"
	FormFieldSelect   = "select"
	FormFieldRadio    = "radio"
	FormFieldCheckbox = "checkbox"
	FormFieldTextarea = "textarea"
	FormFieldYesNo    = "yesno"
)

const (
	ConditionEq       = "eq"
	ConditionNeq      = "neq"
	ConditionIn       = "in"
	ConditionNotEmpty = "not_empty"
)

const (
	EligibilityEq      = "eq"
	EligibilityNeq     = "neq"
	EligibilityIn      = "in"
	EligibilityMin     = "min"
	EligibilityMax     = "max"
	EligibilityBetween = "between"
)

type FormCondition struct {
	FieldKey string   `json:"field_key"`
	Operator string   `json:"operator"`
	Value    string   `json:"value,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type FormEligibility struct {
	Operator  string   `json:"operator"`
	Value     string   `json:"value,omitempty"`
	Values    []string `json:"values,omitempty"`
	Number    *float64 `json:"number,omitempty"` // the limit; the lower one for "between"
	NumberMax *float64 `json:"number_max,omitempty"`
	Message   string   `json:"message,omitempty"`
}

type EventFormField struct {
	ID          uuid.UUID        `json:"id"`
	EventID     uuid.UUID        `json:"event_id"`
	FieldKey    string           `json:"field_key"`
	Label       string           `json:"label"`
	FieldType   string           `json:"field_type"`
	Required    bool             `json:"required"`
	Placeholder string           `json:"placeholder"`
	HelpText    string           `json:"help_text"`
	Options     []string         `json:"options"`
	ShowIf      *FormCondition   `json:"show_if,omitempty"`
	Eligibility *FormEligibility `json:"eligibility,omitempty"`
	SortOrder   int              `json:"sort_order"`
}
