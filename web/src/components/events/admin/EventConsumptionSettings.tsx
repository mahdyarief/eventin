import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'

interface EventConsumptionSettingsProps {
  enabled: boolean
  portionsPerPerson: string
  fieldKey: string
  note: string
  onEnabledChange: (enabled: boolean) => void
  onPortionsChange: (value: string) => void
  onFieldKeyChange: (value: string) => void
  onNoteChange: (value: string) => void
}

export function EventConsumptionSettings({
  enabled,
  portionsPerPerson,
  fieldKey,
  note,
  onEnabledChange,
  onPortionsChange,
  onFieldKeyChange,
  onNoteChange,
}: EventConsumptionSettingsProps) {
  return (
    <div className="grid gap-3 rounded-lg border bg-muted/20 p-4">
      <div className="flex items-start gap-2.5">
        <Checkbox
          id="event-consumption-enabled"
          checked={enabled}
          onCheckedChange={(checked) => onEnabledChange(checked === true)}
        />
        <div className="grid gap-0.5">
          <label htmlFor="event-consumption-enabled" className="cursor-pointer font-medium">
            Hitung kebutuhan konsumsi
          </label>
          <p className="text-xs text-muted-foreground">
            Rekap porsi otomatis dari pendaftaran aktif, termasuk anggota keluarga, dan berkurang
            saat peserta membatalkan pendaftaran.
          </p>
        </div>
      </div>

      {enabled && (
        <div className="grid gap-3 border-t pt-3 grid-cols-[minmax(0,1fr)] @lg:grid-cols-2">
          <label>
            Porsi per orang (default)
            <Input
              type="number"
              min={1}
              max={20}
              step={1}
              value={portionsPerPerson}
              onChange={(e) => onPortionsChange(e.target.value)}
            />
          </label>
          <label>
            Kunci kolom formulir (opsional)
            <Input
              value={fieldKey}
              maxLength={64}
              placeholder="mis. perlu_konsumsi"
              onChange={(e) => onFieldKeyChange(e.target.value.toLowerCase())}
            />
            <span className="text-xs font-normal text-muted-foreground">
              Kosongkan untuk menghitung semua tiket aktif. Isi kunci pertanyaan formulir (ya/tidak,
              centang, atau angka) bila hanya peserta tertentu yang mendapat konsumsi.
            </span>
          </label>
          <label className="@lg:col-span-2">
            Catatan konsumsi (opsional)
            <Input
              value={note}
              maxLength={300}
              placeholder="mis. Nasi box ayam + air mineral"
              onChange={(e) => onNoteChange(e.target.value)}
            />
          </label>
        </div>
      )}
    </div>
  )
}
