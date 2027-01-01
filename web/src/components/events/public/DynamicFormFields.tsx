import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import type { EventFormField } from '@/lib/api/models/event-form'
import { isFormFieldVisible, numberLimits, type FormAnswers } from '@/lib/form-rules'

const inputClass = 'mt-1.5 bg-card font-normal'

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
    <span className="font-normal text-muted-foreground"> (opsional)</span>
  )
  const fieldId = `dyn-${field.field_key}`

  function renderControl() {
    switch (field.field_type) {
      case 'textarea':
        return (
          <Textarea
            id={fieldId}
            className={inputClass + ' min-h-24 rounded-lg px-4 py-3 text-base'}
            value={stringVal}
            placeholder={field.placeholder}
            required={field.required}
            maxLength={2000}
            onChange={(e) => onChange(e.target.value)}
          />
        )
      case 'select':
        return (
          <Select value={stringVal} required={field.required} onValueChange={onChange}>
            <SelectTrigger id={fieldId} size="xl" className={inputClass}>
              <SelectValue placeholder={field.placeholder || 'Pilih salah satu'} />
            </SelectTrigger>
            <SelectContent>
              {field.options.map((opt) => (
                <SelectItem key={opt} value={opt}>
                  {opt}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )
      case 'radio':
        return (
          <RadioGroup
            className="mt-2 space-y-2"
            value={stringVal}
            required={field.required}
            onValueChange={onChange}
          >
            {field.options.map((opt, idx) => {
              const optionId = `${fieldId}-${idx}`
              return (
                <div key={opt} className="flex items-center gap-2">
                  <RadioGroupItem id={optionId} value={opt} />
                  <Label htmlFor={optionId} className="cursor-pointer text-sm font-normal">
                    {opt}
                  </Label>
                </div>
              )
            })}
          </RadioGroup>
        )
      case 'checkbox':
        return (
          <div className="mt-2 space-y-2">
            {field.options.map((opt, idx) => {
              const optionId = `${fieldId}-${idx}`
              const checked = arrayVal.includes(opt)
              return (
                <div key={opt} className="flex items-center gap-2">
                  <Checkbox
                    id={optionId}
                    checked={checked}
                    required={field.required && arrayVal.length === 0}
                    onCheckedChange={(nextChecked) => {
                      const next =
                        nextChecked === true
                          ? [...arrayVal, opt]
                          : arrayVal.filter((item) => item !== opt)
                      onChange(next)
                    }}
                  />
                  <Label htmlFor={optionId} className="cursor-pointer text-sm font-normal">
                    {opt}
                  </Label>
                </div>
              )
            })}
          </div>
        )
      case 'yesno':
        return (
          <RadioGroup
            className="mt-2 flex gap-5"
            value={stringVal}
            required={field.required}
            onValueChange={onChange}
          >
            {(
              [
                ['yes', 'Ya'],
                ['no', 'Tidak'],
              ] as const
            ).map(([token, text]) => {
              const optionId = `${fieldId}-${token}`
              return (
                <div key={token} className="flex items-center gap-2">
                  <RadioGroupItem id={optionId} value={token} />
                  <Label htmlFor={optionId} className="cursor-pointer text-sm font-normal">
                    {text}
                  </Label>
                </div>
              )
            })}
          </RadioGroup>
        )
      case 'email':
        return (
          <Input
            id={fieldId}
            variant="xl"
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
          <Input
            id={fieldId}
            variant="xl"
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
          <Input
            id={fieldId}
            variant="xl"
            className={inputClass}
            type="number"
            step="any"
            {...numberLimits(field.eligibility)}
            value={stringVal}
            placeholder={field.placeholder}
            required={field.required}
            onChange={(e) => onChange(e.target.value)}
          />
        )
      default:
        return (
          <Input
            id={fieldId}
            variant="xl"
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
      <Label htmlFor={fieldId} className="text-sm font-bold">
        {field.label}
        {labelSuffix}
      </Label>
      {renderControl()}
      {field.help_text && (
        <p className="mt-1 text-xs font-normal text-muted-foreground">{field.help_text}</p>
      )}
    </div>
  )
}
