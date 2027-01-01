import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'

interface EventCompactSettingsProps {
  allowFamily: boolean
  maxTicketsPerContact: string
  isPrivate: boolean
  isSeries?: boolean
  requireApproval: boolean
  allowReentry: boolean
  requirePhone: boolean
  onRequirePhoneChange: (checked: boolean) => void
  onAllowFamilyChange: (checked: boolean) => void
  onMaxTicketsChange: (value: string) => void
  onIsPrivateChange: (checked: boolean) => void
  onIsSeriesChange?: (checked: boolean) => void
  onRequireApprovalChange: (checked: boolean) => void
  onAllowReentryChange: (checked: boolean) => void
}

export function EventCompactSettings({
  allowFamily,
  maxTicketsPerContact,
  isPrivate,
  isSeries = false,
  requireApproval,
  allowReentry,
  requirePhone,
  onRequirePhoneChange,
  onAllowFamilyChange,
  onMaxTicketsChange,
  onIsPrivateChange,
  onIsSeriesChange,
  onRequireApprovalChange,
  onAllowReentryChange,
}: EventCompactSettingsProps) {
  return (
    <section className="grid gap-3 rounded-xl border bg-muted/15 p-3.5">
      <h3 className="text-sm font-medium">Pengaturan ringkas</h3>
      <div className="flex items-start gap-2.5">
        <Checkbox
          id="allow-family-registration"
          checked={allowFamily}
          onCheckedChange={(checked) => onAllowFamilyChange(checked === true)}
        />
        <div className="grid gap-0.5">
          <label htmlFor="allow-family-registration" className="cursor-pointer font-medium">
            Izinkan pendaftaran keluarga
          </label>
          <p className="text-xs text-muted-foreground">
            Satu email bisa mendaftarkan beberapa anggota dengan QR terpisah.
          </p>
        </div>
      </div>
      {allowFamily && (
        <label>
          Maks. tiket per kontak email
          <Input
            required
            type="number"
            min={1}
            max={20}
            value={maxTicketsPerContact}
            onChange={(e) => onMaxTicketsChange(e.target.value)}
          />
        </label>
      )}
      <div className="flex items-start gap-2.5">
        <Checkbox
          id="event-is-private"
          checked={isPrivate}
          onCheckedChange={(checked) => onIsPrivateChange(checked === true)}
        />
        <div className="grid gap-0.5">
          <label htmlFor="event-is-private" className="cursor-pointer font-medium">
            Acara privat (khusus undangan)
          </label>
          <p className="text-xs text-muted-foreground">Disembunyikan dari agenda publik.</p>
        </div>
      </div>
      <div className="flex items-start gap-2.5">
        <Checkbox
          id="event-is-series"
          checked={isSeries}
          disabled={!onIsSeriesChange}
          onCheckedChange={(checked) => onIsSeriesChange?.(checked === true)}
        />
        <div className="grid gap-0.5">
          <label htmlFor="event-is-series" className="cursor-pointer font-medium">
            Acara kajian berseri
          </label>
          <p className="text-xs text-muted-foreground">
            Tampilkan acara ini dalam daftar pemilih seri kajian.
          </p>
        </div>
      </div>
      <div className="flex items-start gap-2.5">
        <Checkbox
          id="event-require-approval"
          checked={requireApproval}
          onCheckedChange={(checked) => onRequireApprovalChange(checked === true)}
        />
        <div className="grid gap-0.5">
          <label htmlFor="event-require-approval" className="cursor-pointer font-medium">
            Wajib persetujuan admin
          </label>
          <p className="text-xs text-muted-foreground">
            Tiket QR terbit setelah disetujui panitia.
          </p>
        </div>
      </div>
      <div className="flex items-start gap-2.5">
        <Checkbox
          id="event-allow-reentry"
          checked={allowReentry}
          onCheckedChange={(checked) => onAllowReentryChange(checked === true)}
        />
        <div className="grid gap-0.5">
          <label htmlFor="event-allow-reentry" className="cursor-pointer font-medium">
            Izinkan masuk kembali (re-entry)
          </label>
          <p className="text-xs text-muted-foreground">
            Peserta check-out dapat check-in ulang dengan tiket sama.
          </p>
        </div>
      </div>
      <div className="flex items-start gap-2.5">
        <Checkbox
          id="event-require-phone"
          checked={requirePhone}
          onCheckedChange={(checked) => onRequirePhoneChange(checked === true)}
        />
        <div className="grid gap-0.5">
          <label htmlFor="event-require-phone" className="cursor-pointer font-medium">
            Wajibkan nomor WhatsApp
          </label>
          <p className="text-xs text-muted-foreground">
            Pendaftar harus mengisi nomor WhatsApp yang valid.
          </p>
        </div>
      </div>
    </section>
  )
}
