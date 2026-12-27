import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'

interface AreaQuotaFieldsProps {
  enabled: boolean
  ikhwanCapacity: string
  akhwatCapacity: string
  ikhwanGate: string
  akhwatGate: string
  onEnabledChange: (enabled: boolean) => void
  onIkhwanCapacityChange: (value: string) => void
  onAkhwatCapacityChange: (value: string) => void
  onIkhwanGateChange: (value: string) => void
  onAkhwatGateChange: (value: string) => void
}

export function AreaQuotaFields({
  enabled,
  ikhwanCapacity,
  akhwatCapacity,
  ikhwanGate,
  akhwatGate,
  onEnabledChange,
  onIkhwanCapacityChange,
  onAkhwatCapacityChange,
  onIkhwanGateChange,
  onAkhwatGateChange,
}: AreaQuotaFieldsProps) {
  return (
    <div className="grid gap-3 rounded-xl border bg-muted/20 p-4">
      <div className="flex items-start gap-2.5">
        <Checkbox
          id="enable-area-quota"
          checked={enabled}
          onCheckedChange={(checked) => onEnabledChange(checked === true)}
        />
        <div className="grid gap-0.5">
          <label htmlFor="enable-area-quota" className="cursor-pointer font-medium">
            Pisahkan kuota & gerbang ikhwan / akhwat
          </label>
          <p className="text-xs text-muted-foreground">
            Peserta wajib memilih area saat mendaftar. Kosongkan kuota area jika mengikuti kuota
            acara.
          </p>
        </div>
      </div>

      {enabled && (
        <div className="grid gap-4 pt-1 sm:grid-cols-2">
          <div className="grid gap-3 rounded-lg border bg-background p-3">
            <p className="text-sm font-semibold">Area Ikhwan</p>
            <label>
              Kuota ikhwan <span className="font-normal text-muted-foreground">(opsional)</span>
              <Input
                type="number"
                min={0}
                value={ikhwanCapacity}
                onChange={(e) => onIkhwanCapacityChange(e.target.value)}
                placeholder="Ikuti kuota acara"
              />
            </label>
            <label>
              Gerbang ikhwan <span className="font-normal text-muted-foreground">(opsional)</span>
              <Input
                maxLength={150}
                value={ikhwanGate}
                onChange={(e) => onIkhwanGateChange(e.target.value)}
                placeholder="Contoh: Pintu Utara"
              />
            </label>
          </div>

          <div className="grid gap-3 rounded-lg border bg-background p-3">
            <p className="text-sm font-semibold">Area Akhwat</p>
            <label>
              Kuota akhwat <span className="font-normal text-muted-foreground">(opsional)</span>
              <Input
                type="number"
                min={0}
                value={akhwatCapacity}
                onChange={(e) => onAkhwatCapacityChange(e.target.value)}
                placeholder="Ikuti kuota acara"
              />
            </label>
            <label>
              Gerbang akhwat <span className="font-normal text-muted-foreground">(opsional)</span>
              <Input
                maxLength={150}
                value={akhwatGate}
                onChange={(e) => onAkhwatGateChange(e.target.value)}
                placeholder="Contoh: Pintu Selatan"
              />
            </label>
          </div>
        </div>
      )}
    </div>
  )
}
