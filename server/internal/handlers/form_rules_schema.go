package handlers

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

const (
	MaxFormFields          = 50
	MaxFieldLabelRunes     = 200
	MaxFieldHelpRunes      = 500
	MaxFieldPlaceRunes     = 200
	MaxFieldOptions        = 50
	MaxOptionRunes         = 120
	MaxEligibilityMsgRunes = 300
	MaxTextAnswerRunes     = 500
	MaxTextareaAnswerRunes = 2000
	MaxPhoneAnswerRunes    = 32
)

var fieldKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

func IsValidFieldType(fieldType string) bool {
	switch fieldType {
	case models.FormFieldText,
		models.FormFieldEmail,
		models.FormFieldPhone,
		models.FormFieldNumber,
		models.FormFieldSelect,
		models.FormFieldRadio,
		models.FormFieldCheckbox,
		models.FormFieldTextarea,
		models.FormFieldYesNo:
		return true
	default:
		return false
	}
}

func RequiresOptions(fieldType string) bool {
	switch fieldType {
	case models.FormFieldSelect, models.FormFieldRadio, models.FormFieldCheckbox:
		return true
	default:
		return false
	}
}

func ValidateFields(fields []models.EventFormField) ([]models.EventFormField, error) {
	if len(fields) > MaxFormFields {
		return nil, apperr.New(apperr.KindBadRequest, "Maksimal %d kolom formulir per acara.", MaxFormFields)
	}
	seen := make(map[string]struct{}, len(fields))
	out := make([]models.EventFormField, 0, len(fields))

	for i, raw := range fields {
		normalized, err := validateSingleField(raw, i, seen)
		if err != nil {
			return nil, err
		}
		seen[normalized.FieldKey] = struct{}{}
		out = append(out, normalized)
	}

	if err := validateConditions(out, seen); err != nil {
		return nil, err
	}
	return out, nil
}

func validateSingleField(raw models.EventFormField, order int, seen map[string]struct{}) (models.EventFormField, error) {
	tag := fmt.Sprintf("Kolom %d", order+1)
	key := strings.TrimSpace(raw.FieldKey)
	if !fieldKeyPattern.MatchString(key) {
		return models.EventFormField{}, apperr.New(apperr.KindBadRequest, "%s: kunci kolom harus huruf kecil, angka, atau garis bawah dan diawali huruf.", tag)
	}
	if _, dup := seen[key]; dup {
		return models.EventFormField{}, apperr.New(apperr.KindBadRequest, "%s: kunci kolom '%s' sudah digunakan.", tag, key)
	}
	label := strings.TrimSpace(raw.Label)
	if label == "" || utf8.RuneCountInString(label) > MaxFieldLabelRunes {
		return models.EventFormField{}, apperr.New(apperr.KindBadRequest, "%s: label wajib diisi (maksimal %d karakter).", tag, MaxFieldLabelRunes)
	}
	fieldType := strings.ToLower(strings.TrimSpace(raw.FieldType))
	if !IsValidFieldType(fieldType) {
		return models.EventFormField{}, apperr.New(apperr.KindBadRequest, "%s: jenis input tidak didukung.", tag)
	}
	placeholder := strings.TrimSpace(raw.Placeholder)
	if utf8.RuneCountInString(placeholder) > MaxFieldPlaceRunes {
		return models.EventFormField{}, apperr.New(apperr.KindBadRequest, "%s: placeholder maksimal %d karakter.", tag, MaxFieldPlaceRunes)
	}
	helpText := strings.TrimSpace(raw.HelpText)
	if utf8.RuneCountInString(helpText) > MaxFieldHelpRunes {
		return models.EventFormField{}, apperr.New(apperr.KindBadRequest, "%s: keterangan bantuan maksimal %d karakter.", tag, MaxFieldHelpRunes)
	}
	options, err := normalizeOptions(fieldType, raw.Options, tag)
	if err != nil {
		return models.EventFormField{}, err
	}
	elig, err := normalizeEligibility(fieldType, raw.Eligibility, tag)
	if err != nil {
		return models.EventFormField{}, err
	}
	return models.EventFormField{
		FieldKey:    key,
		Label:       label,
		FieldType:   fieldType,
		Required:    raw.Required,
		Placeholder: placeholder,
		HelpText:    helpText,
		Options:     options,
		ShowIf:      raw.ShowIf,
		Eligibility: elig,
		SortOrder:   order,
	}, nil
}

func normalizeOptions(fieldType string, raw []string, tag string) ([]string, error) {
	if !RequiresOptions(fieldType) {
		return []string{}, nil
	}
	if len(raw) == 0 || len(raw) > MaxFieldOptions {
		return nil, apperr.New(apperr.KindBadRequest, "%s: jenis %s membutuhkan 1 sampai %d pilihan.", tag, fieldType, MaxFieldOptions)
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, opt := range raw {
		clean := strings.TrimSpace(opt)
		if clean == "" || utf8.RuneCountInString(clean) > MaxOptionRunes {
			return nil, apperr.New(apperr.KindBadRequest, "%s: setiap pilihan harus berisi 1 sampai %d karakter.", tag, MaxOptionRunes)
		}
		lower := strings.ToLower(clean)
		if _, dup := seen[lower]; dup {
			return nil, apperr.New(apperr.KindBadRequest, "%s: pilihan '%s' terduplikasi.", tag, clean)
		}
		seen[lower] = struct{}{}
		out = append(out, clean)
	}
	return out, nil
}

func normalizeEligibility(fieldType string, raw *models.FormEligibility, tag string) (*models.FormEligibility, error) {
	if raw == nil {
		return nil, nil
	}
	op := strings.ToLower(strings.TrimSpace(raw.Operator))
	msg := strings.TrimSpace(raw.Message)
	if utf8.RuneCountInString(msg) > MaxEligibilityMsgRunes {
		return nil, apperr.New(apperr.KindBadRequest, "%s: pesan kelayakan maksimal %d karakter.", tag, MaxEligibilityMsgRunes)
	}
	out := &models.FormEligibility{
		Operator: op,
		Value:    strings.TrimSpace(raw.Value),
		Values:   trimNonEmpty(raw.Values),
		Number:   raw.Number,
		Message:  msg,
	}
	switch op {
	case models.EligibilityEq, models.EligibilityNeq:
		if out.Value == "" {
			return nil, apperr.New(apperr.KindBadRequest, "%s: aturan kelayakan membutuhkan nilai pembanding.", tag)
		}
	case models.EligibilityIn:
		if len(out.Values) == 0 {
			return nil, apperr.New(apperr.KindBadRequest, "%s: aturan kelayakan 'in' membutuhkan minimal satu nilai.", tag)
		}
	case models.EligibilityMin, models.EligibilityMax:
		if fieldType != models.FormFieldNumber || out.Number == nil {
			return nil, apperr.New(apperr.KindBadRequest, "%s: aturan min/max hanya untuk input angka dengan nilai batas.", tag)
		}
	case models.EligibilityBetween:
		if fieldType != models.FormFieldNumber || raw.Number == nil || raw.NumberMax == nil || *raw.Number > *raw.NumberMax {
			return nil, apperr.New(apperr.KindBadRequest, "%s: aturan rentang hanya untuk input angka dengan batas minimum yang tidak melebihi maksimum.", tag)
		}
		out.NumberMax = raw.NumberMax
	default:
		return nil, apperr.New(apperr.KindBadRequest, "%s: operator kelayakan tidak valid.", tag)
	}
	return out, nil
}

func validateConditions(fields []models.EventFormField, known map[string]struct{}) error {
	deps := make(map[string]string, len(fields))
	for i := range fields {
		f := &fields[i]
		if f.ShowIf == nil {
			continue
		}
		target := strings.TrimSpace(f.ShowIf.FieldKey)
		op := strings.ToLower(strings.TrimSpace(f.ShowIf.Operator))
		if target == f.FieldKey {
			return apperr.New(apperr.KindBadRequest, "Kolom '%s': kondisi tidak boleh merujuk dirinya sendiri.", f.Label)
		}
		if _, ok := known[target]; !ok {
			return apperr.New(apperr.KindBadRequest, "Kolom '%s': kolom rujukan kondisi '%s' tidak ditemukan.", f.Label, target)
		}
		clean := &models.FormCondition{
			FieldKey: target,
			Operator: op,
			Value:    strings.TrimSpace(f.ShowIf.Value),
			Values:   trimNonEmpty(f.ShowIf.Values),
		}
		if err := validateConditionOp(f.Label, clean); err != nil {
			return err
		}
		f.ShowIf = clean
		deps[f.FieldKey] = target
	}
	return detectConditionCycle(deps)
}

func validateConditionOp(label string, cond *models.FormCondition) error {
	switch cond.Operator {
	case models.ConditionNotEmpty:
		cond.Value = ""
		cond.Values = nil
		return nil
	case models.ConditionEq, models.ConditionNeq:
		if cond.Value == "" {
			return apperr.New(apperr.KindBadRequest, "Kolom '%s': kondisi membutuhkan nilai pembanding.", label)
		}
		cond.Values = nil
		return nil
	case models.ConditionIn:
		if len(cond.Values) == 0 {
			return apperr.New(apperr.KindBadRequest, "Kolom '%s': kondisi 'in' membutuhkan minimal satu nilai.", label)
		}
		cond.Value = ""
		return nil
	default:
		return apperr.New(apperr.KindBadRequest, "Kolom '%s': operator kondisi tidak valid.", label)
	}
}

func detectConditionCycle(deps map[string]string) error {
	for start := range deps {
		visited := map[string]bool{start: true}
		cur := deps[start]
		for cur != "" {
			if visited[cur] {
				return apperr.New(apperr.KindBadRequest, "Kondisi kemunculan formulir tidak boleh melingkar.")
			}
			visited[cur] = true
			cur = deps[cur]
		}
	}
	return nil
}

func trimNonEmpty(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		clean := strings.TrimSpace(item)
		if clean != "" {
			out = append(out, clean)
		}
	}
	return out
}
