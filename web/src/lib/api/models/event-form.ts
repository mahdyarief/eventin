export type FormFieldType =
  'text' | 'email' | 'phone' | 'number' | 'select' | 'radio' | 'checkbox' | 'textarea' | 'yesno'

export type ConditionOperator = 'eq' | 'neq' | 'in' | 'not_empty'
export type EligibilityOperator = 'eq' | 'neq' | 'in' | 'min' | 'max' | 'between'

export interface FormCondition {
  field_key: string
  operator: ConditionOperator
  value?: string
  values?: string[]
}

export interface FormEligibility {
  operator: EligibilityOperator
  value?: string
  values?: string[]
  /** The limit; the lower one for 'between'. */
  number?: number
  number_max?: number
  message?: string
}

export interface EventFormField {
  id: string
  event_id: string
  field_key: string
  label: string
  field_type: FormFieldType
  required: boolean
  placeholder: string
  help_text: string
  options: string[]
  show_if?: FormCondition | null
  eligibility?: FormEligibility | null
  sort_order: number
}

export interface EventFormFieldInput {
  field_key: string
  label: string
  field_type: FormFieldType
  required: boolean
  placeholder: string
  help_text: string
  options: string[]
  show_if?: FormCondition | null
  eligibility?: FormEligibility | null
  sort_order: number
}

export const FORM_FIELD_TYPE_LABELS: Record<FormFieldType, string> = {
  text: 'Teks singkat',
  email: 'Email',
  phone: 'Nomor telepon / WhatsApp',
  number: 'Angka',
  select: 'Pilihan dropdown',
  radio: 'Pilihan tunggal (radio)',
  checkbox: 'Kotak centang (jamak)',
  textarea: 'Paragraf / catatan',
  yesno: 'Ya atau Tidak',
}

export const OPTION_FIELD_TYPES: ReadonlySet<FormFieldType> = new Set([
  'select',
  'radio',
  'checkbox',
])
