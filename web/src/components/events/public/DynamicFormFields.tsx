import type { EventFormField } from '@/lib/api/models/event-form'
import { isFormFieldVisible, type FormAnswers } from '@/lib/form-rules'

const inputClass =
  'mt-1.5 block w-full rounded-xl border border-[#c8d6d1] bg-white px-3.5 py-3 text-base font-normal outline-none focus:border-[#086451] focus:ring-2 focus:ring-[#086451]/20'

export function DynamicFormFields({
  fields,
  answers,
  onChange,
}: {
  fields: EventFormField[]
  answers: FormAnswers
  onChange: (key: string, value: string | string[]) => void
}) {
  if (fields.length === 0) return null

  return (
    <div className="space-y-4">
      {fields.map((f) => {
        if (!isFormFieldVisible(f, fields, answers)) return null
        return (
          <DynamicFieldItem
            key={f.field_key}
            field={f}
            value={answers[f.field_key]}
            onChange={(next) => onChange(f.field_key, next)}
          />
        )
      })}
    </div>
  )
}

function DynamicFieldItem({
  field,
  value,
  onChange,
}: {
  field: EventFormField
  value: string | string[] | undefined
  onChange: (next: string | string[]) => void
}) {
  const stringVal = typeof value === 'string' ? value : ''
  const arrayVal = Array.isArray(value) ? value : []
  const labelSuffix = field.required ? null : (
    <span className="font-normal text-[#526c66]"> (opsional)</span>
  )

  function renderControl() {
    switch (field.field_type) {
      case 'textarea':
        return (
          <textarea
            className={inputClass + ' min-h-24'}
            value={stringVal}
            placeholder={field.placeholder}
            required={field.required}
            maxLength={2000}
            onChange={(e) => onChange(e.target.value)}
          />
        )
      case 'select':
        return (
          <select
            className={inputClass}
            value={stringVal}
            required={field.required}
            onChange={(e) => onChange(e.target.value)}
          >
            <option value="">{field.placeholder || 'Pilih salah satu'}</option>
            {field.options.map((opt) => (
              <option key={opt} value={opt}>
                {opt}
              </option>
            ))}
          </select>
        )
      case 'radio':
        return (
          <div className="mt-2 space-y-2">
            {field.options.map((opt) => (
              <label key={opt} className="flex items-center gap-2 text-sm font-normal">
                <input
                  type="radio"
                  name={`dyn-${field.field_key}`}
                  value={opt}
                  checked={stringVal === opt}
                  required={field.required}
                  onChange={() => onChange(opt)}
                />
                {opt}
              </label>
            ))}
          </div>
        )
      case 'checkbox':
        return (
          <div className="mt-2 space-y-2">
            {field.options.map((opt) => {
              const checked = arrayVal.includes(opt)
              return (
                <label key={opt} className="flex items-center gap-2 text-sm font-normal">
                  <input
                    type="checkbox"
                    checked={checked}
                    onChange={(e) => {
                      const next = e.target.checked
                        ? [...arrayVal, opt]
                        : arrayVal.filter((item) => item !== opt)
                      onChange(next)
                    }}
                  />
                  {opt}
                </label>
              )
            })}
          </div>
        )
      case 'yesno':
        return (
          <div className="mt-2 flex gap-5">
            {[
              ['yes', 'Ya'],
              ['no', 'Tidak'],
            ].map(([token, text]) => (
              <label key={token} className="flex items-center gap-2 text-sm font-normal">
                <input
                  type="radio"
                  name={`dyn-${field.field_key}`}
                  value={token}
                  checked={stringVal === token}
                  required={field.required}
                  onChange={() => onChange(token)}
                />
                {text}
              </label>
            ))}
          </div>
        )
      case 'email':
        return (
          <input
            className={inputClass}
            type="email"
            value={stringVal}
            placeholder={field.placeholder}
            required={field.required}
            maxLength={254}
            onChange={(e) => onChange(e.target.value)}
          />
        )
      case 'phone':
        return (
          <input
            className={inputClass}
            type="tel"
            value={stringVal}
            placeholder={field.placeholder}
            required={field.required}
            maxLength={32}
            onChange={(e) => onChange(e.target.value)}
          />
        )
      case 'number':
        return (
          <input
            className={inputClass}
            type="number"
            step="any"
            value={stringVal}
            placeholder={field.placeholder}
            required={field.required}
            onChange={(e) => onChange(e.target.value)}
          />
        )
      default:
        return (
          <input
            className={inputClass}
            type="text"
            value={stringVal}
            placeholder={field.placeholder}
            required={field.required}
            maxLength={500}
            onChange={(e) => onChange(e.target.value)}
          />
        )
    }
  }

  return (
    <div className="block text-sm font-bold">
      <span>
        {field.label}
        {labelSuffix}
      </span>
      {renderControl()}
      {field.help_text && (
        <p className="mt-1 text-xs font-normal text-[#526c66]">{field.help_text}</p>
      )}
    </div>
  )
}
