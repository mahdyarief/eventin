package handlers

import (
	"fmt"
	"net/mail"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"eventin/internal/lib/apperr"
	"eventin/internal/models"
)

var phonePattern = regexp.MustCompile(`^[0-9+\-\s()]+$`)

func normalizeYesNoToken(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "yes", "ya", "true", "1":
		return "yes", true
	case "no", "tidak", "false", "0":
		return "no", true
	default:
		return "", false
	}
}

func scalarEquals(actual string, expected string) bool {
	if a, ok := normalizeYesNoToken(actual); ok {
		if e, eok := normalizeYesNoToken(expected); eok {
			return a == e
		}
	}
	return strings.EqualFold(strings.TrimSpace(actual), strings.TrimSpace(expected))
}

func extractAnswerStrings(val any) []string {
	if val == nil {
		return nil
	}
	switch typed := val.(type) {
	case string:
		clean := strings.TrimSpace(typed)
		if clean == "" {
			return nil
		}
		return []string{clean}
	case bool:
		if typed {
			return []string{"yes"}
		}
		return []string{"no"}
	case float64:
		return []string{strconv.FormatFloat(typed, 'f', -1, 64)}
	case int:
		return []string{strconv.Itoa(typed)}
	case []string:
		return trimNonEmpty(typed)
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			out = append(out, extractAnswerStrings(item)...)
		}
		return out
	default:
		return nil
	}
}

func EvaluateCondition(cond *models.FormCondition, answers map[string]any) bool {
	if cond == nil {
		return true
	}
	values := extractAnswerStrings(answers[cond.FieldKey])
	switch cond.Operator {
	case models.ConditionNotEmpty:
		return len(values) > 0
	case models.ConditionEq:
		return anyMatches(values, func(v string) bool { return scalarEquals(v, cond.Value) })
	case models.ConditionNeq:
		if len(values) == 0 {
			return false
		}
		return !anyMatches(values, func(v string) bool { return scalarEquals(v, cond.Value) })
	case models.ConditionIn:
		return anyMatches(values, func(v string) bool {
			return anyMatches(cond.Values, func(target string) bool { return scalarEquals(v, target) })
		})
	default:
		return false
	}
}

func anyMatches(items []string, fn func(string) bool) bool {
	for _, item := range items {
		if fn(item) {
			return true
		}
	}
	return false
}

func isFieldVisible(field models.EventFormField, byKey map[string]models.EventFormField, answers map[string]any, depth int) bool {
	if field.ShowIf == nil {
		return true
	}
	if depth > MaxFormFields {
		return false
	}
	parent, ok := byKey[field.ShowIf.FieldKey]
	if ok && !isFieldVisible(parent, byKey, answers, depth+1) {
		return false
	}
	return EvaluateCondition(field.ShowIf, answers)
}

// ValidateAnswers validates registration answers against the event's form
// definition. Hidden fields (whose show_if condition is false) are neither
// required nor stored.
func ValidateAnswers(fields []models.EventFormField, raw map[string]any) (map[string]any, error) {
	if len(fields) == 0 {
		return map[string]any{}, nil
	}
	byKey := make(map[string]models.EventFormField, len(fields))
	for _, f := range fields {
		byKey[f.FieldKey] = f
	}
	cleaned := make(map[string]any, len(fields))
	for _, f := range fields {
		if !isFieldVisible(f, byKey, raw, 0) {
			continue
		}
		val, provided, err := validateAnswerValue(f, raw[f.FieldKey])
		if err != nil {
			return nil, err
		}
		if !provided && f.Required {
			return nil, apperr.New(apperr.KindBadRequest, "Kolom '%s' wajib diisi.", f.Label)
		}
		if !provided {
			continue
		}
		if err := checkEligibility(f, val); err != nil {
			return nil, err
		}
		cleaned[f.FieldKey] = val
	}
	return cleaned, nil
}

func validateAnswerValue(f models.EventFormField, raw any) (any, bool, error) {
	if raw == nil {
		return nil, false, nil
	}
	switch f.FieldType {
	case models.FormFieldText:
		return validateText(f.Label, raw, MaxTextAnswerRunes)
	case models.FormFieldTextarea:
		return validateText(f.Label, raw, MaxTextareaAnswerRunes)
	case models.FormFieldEmail:
		return validateEmail(f.Label, raw)
	case models.FormFieldPhone:
		return validatePhone(f.Label, raw)
	case models.FormFieldNumber:
		return validateNumber(f.Label, raw)
	case models.FormFieldYesNo:
		return validateYesNo(f.Label, raw)
	case models.FormFieldSelect, models.FormFieldRadio:
		return validateSingleChoice(f, raw)
	case models.FormFieldCheckbox:
		return validateMultiChoice(f, raw)
	default:
		return nil, false, apperr.New(apperr.KindBadRequest, "Jenis input '%s' tidak didukung.", f.Label)
	}
}

func validateText(label string, raw any, maxRunes int) (any, bool, error) {
	s, ok := raw.(string)
	if !ok {
		return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus berupa teks.", label)
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false, nil
	}
	if utf8.RuneCountInString(s) > maxRunes {
		return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' maksimal %d karakter.", label, maxRunes)
	}
	return s, true, nil
}

func validateEmail(label string, raw any) (any, bool, error) {
	s, ok := raw.(string)
	if !ok {
		return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus berupa email.", label)
	}
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return nil, false, nil
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s || len(s) > 254 {
		return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus berisi email yang valid.", label)
	}
	return s, true, nil
}

func validatePhone(label string, raw any) (any, bool, error) {
	s, ok := raw.(string)
	if !ok {
		return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus berupa nomor telepon.", label)
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false, nil
	}
	if utf8.RuneCountInString(s) > MaxPhoneAnswerRunes || !phonePattern.MatchString(s) {
		return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus berisi nomor telepon yang valid.", label)
	}
	return s, true, nil
}

func validateNumber(label string, raw any) (any, bool, error) {
	switch v := raw.(type) {
	case float64:
		return v, true, nil
	case int:
		return float64(v), true, nil
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return nil, false, nil
		}
		num, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus berupa angka.", label)
		}
		return num, true, nil
	default:
		return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus berupa angka.", label)
	}
}

func validateYesNo(label string, raw any) (any, bool, error) {
	switch v := raw.(type) {
	case bool:
		if v {
			return "yes", true, nil
		}
		return "no", true, nil
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return nil, false, nil
		}
		token, ok := normalizeYesNoToken(s)
		if !ok {
			return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus dijawab ya atau tidak.", label)
		}
		return token, true, nil
	default:
		return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus dijawab ya atau tidak.", label)
	}
}

func validateSingleChoice(f models.EventFormField, raw any) (any, bool, error) {
	s, ok := raw.(string)
	if !ok {
		return nil, false, apperr.New(apperr.KindBadRequest, "Kolom '%s' harus berupa pilihan tunggal.", f.Label)
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, false, nil
	}
	if !slices.Contains(f.Options, s) {
		return nil, false, apperr.New(apperr.KindBadRequest, "Pilihan pada kolom '%s' tidak valid.", f.Label)
	}
	return s, true, nil
}

func validateMultiChoice(f models.EventFormField, raw any) (any, bool, error) {
	items := extractAnswerStrings(raw)
	if len(items) == 0 {
		return nil, false, nil
	}
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if !slices.Contains(f.Options, item) {
			return nil, false, apperr.New(apperr.KindBadRequest, "Pilihan '%s' pada kolom '%s' tidak valid.", item, f.Label)
		}
		if _, dup := seen[item]; dup {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out, true, nil
}

func checkEligibility(f models.EventFormField, val any) error {
	rule := f.Eligibility
	if rule == nil {
		return nil
	}
	if evaluateEligibility(rule, val) {
		return nil
	}
	msg := rule.Message
	if msg == "" {
		msg = fmt.Sprintf("Jawaban pada kolom '%s' tidak memenuhi syarat pendaftaran.", f.Label)
	}
	return apperr.New(apperr.KindBadRequest, "%s", msg)
}

func evaluateEligibility(rule *models.FormEligibility, val any) bool {
	switch rule.Operator {
	case models.EligibilityMin:
		return numberWithin(val, rule.Number, nil)
	case models.EligibilityMax:
		return numberWithin(val, nil, rule.Number)
	case models.EligibilityBetween:
		return numberWithin(val, rule.Number, rule.NumberMax)
	}
	values := extractAnswerStrings(val)
	switch rule.Operator {
	case models.EligibilityEq:
		return anyMatches(values, func(v string) bool { return scalarEquals(v, rule.Value) })
	case models.EligibilityNeq:
		return !anyMatches(values, func(v string) bool { return scalarEquals(v, rule.Value) })
	case models.EligibilityIn:
		return anyMatches(values, func(v string) bool {
			return anyMatches(rule.Values, func(target string) bool { return scalarEquals(v, target) })
		})
	default:
		return false
	}
}

// numberWithin reports whether val is a number inside the inclusive limits. A
// comparison with NaN is false, so NaN never passes.
func numberWithin(val any, lower, upper *float64) bool {
	num, ok := val.(float64)
	return ok && (lower != nil || upper != nil) &&
		(lower == nil || num >= *lower) &&
		(upper == nil || num <= *upper)
}
