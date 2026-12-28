import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'

export interface TimezoneOption {
  name: string
  label: string
  offset: string
}

interface TextFieldProps {
  name: string
  value: string
  onChange: (event: React.ChangeEvent<HTMLInputElement>) => void
}

interface EventScheduleFieldsProps {
  options: TimezoneOption[]
  timezone: string
  onTimezoneChange: (value: string) => void
  startsAtField: TextFieldProps
  opensAtField: TextFieldProps
  closesAtField: TextFieldProps
}

export function EventScheduleFields({
  options,
  timezone,
  onTimezoneChange,
  startsAtField,
  opensAtField,
  closesAtField,
}: EventScheduleFieldsProps) {
  return (
    <fieldset className="grid min-w-0 gap-4 border-y py-5 sm:grid-cols-2">
      <label>
        Zona waktu
        <Select value={timezone} onValueChange={onTimezoneChange}>
          <SelectTrigger size="lg" className="font-normal">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {options.map((zone) => (
              <SelectItem key={zone.name} value={zone.name}>
                {zone.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </label>
      <label>
        Acara dimulai
        <Input required type="datetime-local" {...startsAtField} />
      </label>
      <label>
        Pendaftaran dibuka
        <Input required type="datetime-local" {...opensAtField} />
      </label>
      <label>
        Pendaftaran ditutup
        <Input required type="datetime-local" {...closesAtField} />
      </label>
    </fieldset>
  )
}
