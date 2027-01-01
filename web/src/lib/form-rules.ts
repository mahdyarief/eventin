import type { EventFormField, FormCondition, FormEligibility } from '@/lib/api/models/event-form'

export type FormAnswers = Record<string, string | string[]>

function normalizeYesNo(raw: string): string | null {
  switch (raw.trim().toLowerCase()) {
    case 'yes':
    case 'ya':
    case 'true':
    case '1':
      return 'yes'
    case 'no':
    case 'tidak':
    case 'false':
    case '0':
      return 'no'
    default:
      return null
  }
}

function scalarEquals(actual: string, expected: string): boolean {
  const a = normalizeYesNo(actual)
  const e = normalizeYesNo(expected)
  if (a && e) return a === e
  return actual.trim().toLowerCase() === expected.trim().toLowerCase()
}

function toStringList(value: string | string[] | undefined): string[] {
  if (!value) return []
  if (Array.isArray(value)) return value.map((item) => item.trim()).filter(Boolean)
  const trimmed = value.trim()
  return trimmed ? [trimmed] : []
}

export function evaluateShowIf(cond: FormCondition | null | undefined, answers: FormAnswers) {
  if (!cond) return true
  const values = toStringList(answers[cond.field_key])
  switch (cond.operator) {
    case 'not_empty':
      return values.length > 0
    case 'eq':
      return values.some((v) => scalarEquals(v, cond.value ?? ''))
    case 'neq':
      if (values.length === 0) return false
      return !values.some((v) => scalarEquals(v, cond.value ?? ''))
    case 'in': {
      const allowed = cond.values ?? []
      return values.some((v) => allowed.some((target) => scalarEquals(v, target)))
    }
    default:
      return false
  }
}

export function isFormFieldVisible(
  field: EventFormField,
  fields: EventFormField[],
  answers: FormAnswers,
  depth = 0,
): boolean {
  if (!field.show_if) return true
  if (depth > fields.length) return false
  const parent = fields.find((item) => item.field_key === field.show_if?.field_key)
  if (parent && !isFormFieldVisible(parent, fields, answers, depth + 1)) return false
  return evaluateShowIf(field.show_if, answers)
}

function normalizeVisibleValue(field: EventFormField, raw: string | string[] | undefined): unknown {
  if (Array.isArray(raw)) return raw.length > 0 ? raw : undefined
  const trimmed = raw?.trim() ?? ''
  if (!trimmed) return undefined
  return field.field_type === 'number' ? Number(trimmed) : trimmed
}

export function collectVisibleAnswers(
  fields: EventFormField[],
  answers: FormAnswers,
): Record<string, unknown> {
  const payload: Record<string, unknown> = {}
  for (const field of fields) {
    if (!isFormFieldVisible(field, fields, answers)) continue
    const normalized = normalizeVisibleValue(field, answers[field.field_key])
    if (normalized !== undefined) payload[field.field_key] = normalized
  }
  return payload
}

/** Input attributes for a number field's limits; the server enforces the same rule. */
export function numberLimits(rule?: FormEligibility | null): { min?: number; max?: number } {
  if (rule?.operator === 'min') return { min: rule.number }
  if (rule?.operator === 'max') return { max: rule.number }
  if (rule?.operator === 'between') return { min: rule.number, max: rule.number_max }
  return {}
}
