import {
  OPTION_FIELD_TYPES,
  type ConditionOperator,
  type EligibilityOperator,
  type EventFormField,
  type EventFormFieldInput,
  type FormFieldType,
} from '@/lib/api/models/event-form'

export interface DraftFormField {
  key: string
  field_key: string
  label: string
  field_type: FormFieldType
  required: boolean
  placeholder: string
  help_text: string
  optionsText: string
  showIfField: string
  showIfOperator: ConditionOperator
  showIfValue: string
  eligibilityOperator: '' | EligibilityOperator
  eligibilityValue: string
  eligibilityMax: string
  eligibilityMessage: string
}

export function isNumberRule(operator: DraftFormField['eligibilityOperator']): boolean {
  return operator === 'min' || operator === 'max' || operator === 'between'
}

export function slugifyFieldKey(label: string): string {
  const base = label
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^_+|_+$/g, '')
  if (!base) return ''
  return /^[a-z]/.test(base) ? base.slice(0, 64) : `f_${base}`.slice(0, 64)
}

function formatEligibilityValue(elig: EventFormField['eligibility']): string {
  if (!elig) return ''
  if (isNumberRule(elig.operator)) return String(elig.number ?? '')
  if (elig.operator === 'in') return (elig.values ?? []).join(', ')
  return elig.value ?? ''
}

export function fromServerFormField(field: EventFormField): DraftFormField {
  const showIf = field.show_if
  const elig = field.eligibility
  return {
    key: field.id,
    field_key: field.field_key,
    label: field.label,
    field_type: field.field_type,
    required: field.required,
    placeholder: field.placeholder,
    help_text: field.help_text,
    optionsText: (field.options ?? []).join('\n'),
    showIfField: showIf?.field_key ?? '',
    showIfOperator: showIf?.operator ?? 'eq',
    showIfValue:
      showIf?.operator === 'in' ? (showIf.values ?? []).join(', ') : (showIf?.value ?? ''),
    eligibilityOperator: elig?.operator ?? '',
    eligibilityValue: formatEligibilityValue(elig),
    eligibilityMax: String(elig?.number_max ?? ''),
    eligibilityMessage: elig?.message ?? '',
  }
}

export function emptyDraftFormField(): DraftFormField {
  return {
    key: crypto.randomUUID(),
    field_key: '',
    label: '',
    field_type: 'text',
    required: false,
    placeholder: '',
    help_text: '',
    optionsText: '',
    showIfField: '',
    showIfOperator: 'eq',
    showIfValue: '',
    eligibilityOperator: '',
    eligibilityValue: '',
    eligibilityMax: '',
    eligibilityMessage: '',
  }
}

function splitCommaList(raw: string): string[] {
  return raw
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
}

export function draftToFormPayload(draft: DraftFormField, order: number): EventFormFieldInput {
  const options = OPTION_FIELD_TYPES.has(draft.field_type)
    ? draft.optionsText
        .split('\n')
        .map((s) => s.trim())
        .filter(Boolean)
    : []

  const show_if = draft.showIfField
    ? {
        field_key: draft.showIfField,
        operator: draft.showIfOperator,
        value: draft.showIfOperator === 'in' ? undefined : draft.showIfValue.trim() || undefined,
        values: draft.showIfOperator === 'in' ? splitCommaList(draft.showIfValue) : undefined,
      }
    : null

  const op = draft.eligibilityOperator
  const eligibility = op
    ? {
        operator: op,
        value: op === 'eq' || op === 'neq' ? draft.eligibilityValue.trim() : undefined,
        values: op === 'in' ? splitCommaList(draft.eligibilityValue) : undefined,
        number: isNumberRule(op) ? Number(draft.eligibilityValue) : undefined,
        number_max: op === 'between' ? Number(draft.eligibilityMax) : undefined,
        message: draft.eligibilityMessage.trim() || undefined,
      }
    : null

  return {
    field_key: draft.field_key.trim(),
    label: draft.label.trim(),
    field_type: draft.field_type,
    required: draft.required,
    placeholder: draft.placeholder.trim(),
    help_text: draft.help_text.trim(),
    options,
    show_if,
    eligibility,
    sort_order: order,
  }
}
