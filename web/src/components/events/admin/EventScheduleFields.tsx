import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { TimezoneOption } from '@/lib/event-editor'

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
  hijriDate: string
  endTimeLabel: string
  onHijriDateChange: (value: string) => void
  onEndTimeLabelChange: (value: string) => void
}

export function EventScheduleFields({
  options,
  timezone,
  onTimezoneChange,
  startsAtField,
  opensAtField,
  closesAtField,
  hijriDate,
  endTimeLabel,
  onHijriDateChange,
  onEndTimeLabelChange,
}: EventScheduleFieldsProps) {
  return (
    <fieldset className="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-4 border-y py-5 @lg:grid-cols-2">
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
        Acara dimulai (tanggal Masehi)
        <Input required type="datetime-local" {...startsAtField} />
      </label>
      <label>
        Tanggal Hijriah (opsional)
        <Input
          maxLength={250}
          value={hijriDate}
          onChange={(e) => onHijriDateChange(e.target.value)}
          placeholder="Contoh: 30 Rajab 1448 H"
        />
        <span className="text-xs font-normal text-muted-foreground">
          Ditampilkan persis seperti tertulis. Kosongkan untuk tanggal Hijriah otomatis.
        </span>
      </label>
      <label>
        Waktu selesai (opsional)
        <Input
          maxLength={250}
          value={endTimeLabel}
          onChange={(e) => onEndTimeLabelChange(e.target.value)}
          placeholder="Contoh: Dzuhur atau 11.30 WIB"
        />
        <span className="text-xs font-normal text-muted-foreground">
          Teks bebas, tampil setelah jam mulai.
        </span>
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
