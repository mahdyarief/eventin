import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventLink, EventStatus, ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { EVENT_CUSTOM_LIMITS, isSafeHttpsUrl, isValidHexColor } from '@/lib/event-customization'

import { AreaQuotaFields } from './AreaQuotaFields'
import { EventBannerField } from './EventBannerField'
import { EventConsumptionSettings } from './EventConsumptionSettings'
import { EventCustomizationFields } from './EventCustomizationFields'
import { LocationDirectoryPicker, SpeakerDirectoryPicker } from './EventDirectoryPickers'
import { RichTextEditor } from './RichTextEditor'

const zones = [
  { name: 'Asia/Jakarta', label: 'WIB · Jakarta', offset: '+07:00' },
  { name: 'Asia/Makassar', label: 'WITA · Makassar', offset: '+08:00' },
  { name: 'Asia/Jayapura', label: 'WIT · Jayapura', offset: '+09:00' },
]

export default function EventForm({ event, onDone }: { event?: ManagedEvent; onDone: () => void }) {
  // For events created by another client, show UTC explicitly rather than guessing the browser's zone.
  const options =
    zones.some((zone) => zone.name === event?.timezone) || !event
      ? zones
      : [...zones, { name: 'UTC', label: 'UTC', offset: '+00:00' }]
  const initialZone =
    options.find((zone) => zone.name === event?.timezone) ??
    (event ? options[options.length - 1] : options[0])
  function localTime(value?: string) {
    if (!value) return ''
    return new Intl.DateTimeFormat('sv-SE', {
      timeZone: initialZone.name,
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    })
      .format(new Date(value))
      .replace(' ', 'T')
  }
  const hasRegistrations = Boolean(event?.registered)
  const isLifecycleLocked = event?.status === 'cancelled' || event?.status === 'archived'
  const [slug, setSlug] = useState(event?.slug ?? '')
  const [customSlug, setCustomSlug] = useState(Boolean(event))
  const [speakerId, setSpeakerId] = useState(event?.speaker_id ?? '')
  const [locationId, setLocationId] = useState(event?.location_id ?? '')
  const [descriptionHtml, setDescriptionHtml] = useState(event?.description_html ?? '')
  const [themeColor, setThemeColor] = useState(event?.theme_color ?? '')
  const [ctaText, setCtaText] = useState(event?.cta_text ?? '')
  const [extraLinks, setExtraLinks] = useState<EventLink[]>(event?.extra_links ?? [])
  const [ticketHolderInfo, setTicketHolderInfo] = useState(event?.ticket_holder_info ?? '')
  const [allowFamily, setAllowFamily] = useState(Boolean(event?.allow_family_registration))
  const [maxTicketsPerContact, setMaxTicketsPerContact] = useState(
    String(event?.max_tickets_per_contact ?? 4),
  )
  const [waitlistOfferHours, setWaitlistOfferHours] = useState(
    String(event?.waitlist_offer_hours ?? 24),
  )
  const [isPrivate, setIsPrivate] = useState(Boolean(event?.is_private))
  const [requireApproval, setRequireApproval] = useState(Boolean(event?.require_approval))
  const [allowReentry, setAllowReentry] = useState(Boolean(event?.allow_reentry))
  const [consumptionEnabled, setConsumptionEnabled] = useState(Boolean(event?.consumption_enabled))
  const [consumptionPortions, setConsumptionPortions] = useState(
    String(event?.consumption_portions_per_person ?? 1),
  )
  const [consumptionFieldKey, setConsumptionFieldKey] = useState(event?.consumption_field_key ?? '')
  const [consumptionNote, setConsumptionNote] = useState(event?.consumption_note ?? '')
  const [enableAreaQuota, setEnableAreaQuota] = useState(Boolean(event?.enable_area_quota))
  const [ikhwanCapacity, setIkhwanCapacity] = useState(
    event?.ikhwan_capacity != null ? String(event.ikhwan_capacity) : '',
  )
  const [akhwatCapacity, setAkhwatCapacity] = useState(
    event?.akhwat_capacity != null ? String(event.akhwat_capacity) : '',
  )
  const [ikhwanGate, setIkhwanGate] = useState(event?.ikhwan_gate ?? '')
  const [akhwatGate, setAkhwatGate] = useState(event?.akhwat_gate ?? '')
  const [validation, setValidation] = useState('')
  const submitLabel = event ? 'Simpan perubahan' : 'Buat acara'
  const save = useMutation(adminEventQueries.save())

  const form = useTextForm(
    {
      title: event?.title ?? '',
      speaker: event?.speaker ?? '',
      location: event?.location ?? '',
      gate: event?.gate ?? '',
      capacity: event?.capacity?.toString() ?? '',
      timezone: initialZone.name,
      status: event?.status ?? 'draft',
      starts_at: localTime(event?.starts_at),
      registration_opens_at: localTime(event?.registration_opens_at),
      registration_closes_at: localTime(event?.registration_closes_at),
    },
    (values) => {
      const field = (name: keyof typeof values) => values[name].trim()
      const zone = options.find((item) => item.name === field('timezone'))!
      const date = (name: keyof typeof values) =>
        new Date(`${field(name)}:00${zone.offset}`).toISOString()
      const opens = date('registration_opens_at')
      const closes = date('registration_closes_at')
      if (opens >= closes) {
        setValidation('Tentukan waktu penutupan setelah pendaftaran dibuka.')
        return
      }
      if (descriptionHtml.length > 20000) {
        setValidation('Deskripsi acara maksimal 20.000 karakter.')
        return
      }
      const trimmedColor = themeColor.trim()
      if (trimmedColor && !isValidHexColor(trimmedColor)) {
        setValidation('Warna tema harus berupa kode hex 6 digit, misalnya #086451.')
        return
      }
      if (extraLinks.length > EVENT_CUSTOM_LIMITS.extraLinks) {
        setValidation(`Tautan informasi tambahan maksimal ${EVENT_CUSTOM_LIMITS.extraLinks} item.`)
        return
      }
      const invalidLink = extraLinks.find((link) => !link.label.trim() || !isSafeHttpsUrl(link.url))
      if (invalidLink) {
        setValidation('Setiap tautan tambahan wajib memiliki label dan URL HTTPS yang valid.')
        return
      }
      const parsedMaxTickets = allowFamily ? Number(maxTicketsPerContact) : 1
      const parsedWaitlistHours = Number(waitlistOfferHours || 24)
      if (
        !Number.isInteger(parsedWaitlistHours) ||
        parsedWaitlistHours < 1 ||
        parsedWaitlistHours > 168
      ) {
        setValidation('Batas waktu klaim daftar tunggu harus antara 1 dan 168 jam.')
        return
      }
      if (
        allowFamily &&
        (!Number.isInteger(parsedMaxTickets) || parsedMaxTickets < 1 || parsedMaxTickets > 20)
      ) {
        setValidation('Batas tiket per kontak email harus bilangan bulat antara 1 dan 20.')
        return
      }
      const parseOptionalQuota = (raw: string) => {
        const trimmed = raw.trim()
        if (!trimmed) return null
        const n = Number(trimmed)
        return Number.isInteger(n) && n >= 0 ? n : Number.NaN
      }
      const parsedIkhwanCap = enableAreaQuota ? parseOptionalQuota(ikhwanCapacity) : null
      const parsedAkhwatCap = enableAreaQuota ? parseOptionalQuota(akhwatCapacity) : null
      if (Number.isNaN(parsedIkhwanCap) || Number.isNaN(parsedAkhwatCap)) {
        setValidation('Kuota area ikhwan dan akhwat harus berupa bilangan bulat non-negatif.')
        return
      }
      const parsedPortions = Number(consumptionPortions || 1)
      if (!Number.isInteger(parsedPortions) || parsedPortions < 1 || parsedPortions > 20) {
        setValidation('Jumlah porsi konsumsi per orang harus bilangan bulat antara 1 dan 20.')
        return
      }
      setValidation('')
      save.mutate(
        {
          id: event?.id,
          body: {
            title: field('title'),
            slug: hasRegistrations && event ? event.slug : slug,
            speaker: field('speaker'),
            speaker_id: speakerId || null,
            location: field('location'),
            location_id: locationId || null,
            gate: field('gate'),
            capacity: Number(field('capacity')),
            enable_area_quota: enableAreaQuota,
            ikhwan_capacity: parsedIkhwanCap,
            akhwat_capacity: parsedAkhwatCap,
            ikhwan_gate: enableAreaQuota ? ikhwanGate.trim() : '',
            akhwat_gate: enableAreaQuota ? akhwatGate.trim() : '',
            allow_family_registration: allowFamily,
            max_tickets_per_contact: parsedMaxTickets,
            waitlist_offer_hours: parsedWaitlistHours,
            is_private: isPrivate,
            require_approval: requireApproval,
            allow_reentry: allowReentry,
            consumption_enabled: consumptionEnabled,
            consumption_portions_per_person: parsedPortions,
            consumption_field_key: consumptionFieldKey.trim(),
            consumption_note: consumptionNote.trim(),
            timezone: zone.name,
            starts_at: date('starts_at'),
            registration_opens_at: opens,
            registration_closes_at: closes,
            status: field('status') as EventStatus,
            description_html: descriptionHtml,
            theme_color: trimmedColor,
            cta_text: ctaText.trim(),
            extra_links: extraLinks.map((link) => ({
              label: link.label.trim(),
              url: link.url.trim(),
            })),
            ticket_holder_info: ticketHolderInfo.trim(),
          },
        },
        {
          onSuccess: () => {
            toast.success(event ? 'Perubahan disimpan' : 'Acara dibuat')
            onDone()
          },
        },
      )
    },
  )

  return (
    <form
      onSubmit={form.onSubmit}
      className="flex flex-col gap-5 px-5 pb-6 [&_label]:grid [&_label]:min-w-0 [&_label]:gap-1.5 [&_label]:font-medium [&_select]:h-10 [&_select]:rounded-md [&_select]:border [&_select]:bg-background [&_select]:px-2"
    >
      <EventBannerField event={event} />
      <label>
        Judul acara
        <Input
          required
          {...form.field('title')}
          placeholder="Kajian Ahad Pagi"
          onChange={(e) => {
            form.setValue('title', e.target.value)
            if (!customSlug)
              setSlug(
                e.target.value
                  .toLowerCase()
                  .replace(/[^a-z0-9]+/g, '-')
                  .slice(0, 100)
                  .replace(/^-|-$/g, ''),
              )
          }}
        />
      </label>
      <label>
        Alamat halaman acara
        <div className="flex items-center gap-2">
          <span className="text-muted-foreground">/e/</span>
          <Input
            required
            value={hasRegistrations ? event?.slug : slug}
            readOnly={hasRegistrations}
            maxLength={100}
            onChange={(e) => {
              setCustomSlug(true)
              setSlug(e.target.value.toLowerCase())
            }}
            pattern="[a-z0-9]+(-[a-z0-9]+)*"
            title="Gunakan huruf kecil, angka, dan tanda hubung."
            placeholder="kajian-ahad-pagi"
          />
        </div>
        {event && !hasRegistrations && slug !== event.slug && (
          <span className="text-amber-700 dark:text-amber-300">
            Mengubah alamat akan memutus tautan lama.
          </span>
        )}
      </label>
      <label>
        Pemateri (opsional)
        <SpeakerDirectoryPicker
          speakerId={speakerId}
          onSelect={(nextId, displayName) => {
            setSpeakerId(nextId)
            if (displayName) form.setValue('speaker', displayName)
          }}
        />
        <Input {...form.field('speaker')} placeholder="Atau ketik nama pemateri secara manual" />
      </label>
      <label>
        Lokasi
        <LocationDirectoryPicker
          locationId={locationId}
          onSelect={(nextId, name, defaultGate) => {
            setLocationId(nextId)
            if (name) form.setValue('location', name)
            if (defaultGate && !form.field('gate').value.trim()) {
              form.setValue('gate', defaultGate)
            }
          }}
        />
        <Input
          required
          {...form.field('location')}
          placeholder="Atau ketik nama lokasi secara manual"
        />
      </label>
      <div className="grid gap-4 sm:grid-cols-2">
        <label>
          Gerbang (opsional)
          <Input {...form.field('gate')} />
        </label>
        <label>
          Kuota peserta
          <Input
            required
            type="number"
            {...form.field('capacity')}
            min={Math.max(1, event?.registered ?? 0)}
          />
        </label>
      </div>
      <AreaQuotaFields
        enabled={enableAreaQuota}
        ikhwanCapacity={ikhwanCapacity}
        akhwatCapacity={akhwatCapacity}
        ikhwanGate={ikhwanGate}
        akhwatGate={akhwatGate}
        onEnabledChange={setEnableAreaQuota}
        onIkhwanCapacityChange={setIkhwanCapacity}
        onAkhwatCapacityChange={setAkhwatCapacity}
        onIkhwanGateChange={setIkhwanGate}
        onAkhwatGateChange={setAkhwatGate}
      />
      <div className="grid gap-3 rounded-xl border bg-muted/20 p-4">
        <div className="flex items-start gap-2.5">
          <Checkbox
            id="allow-family-registration"
            checked={allowFamily}
            onCheckedChange={(checked) => setAllowFamily(checked === true)}
          />
          <div className="grid gap-0.5">
            <label htmlFor="allow-family-registration" className="cursor-pointer font-medium">
              Izinkan pendaftaran keluarga
            </label>
            <p className="text-xs text-muted-foreground">
              Satu kontak email dapat mendaftarkan beberapa anggota bernama dengan QR terpisah.
            </p>
          </div>
        </div>
        {allowFamily && (
          <label className="max-w-xs">
            Maks. tiket per kontak email
            <Input
              required
              type="number"
              min={1}
              max={20}
              value={maxTicketsPerContact}
              onChange={(e) => setMaxTicketsPerContact(e.target.value)}
            />
          </label>
        )}
      </div>
      <label className="max-w-xs">
        Batas klaim daftar tunggu (jam)
        <Input
          required
          type="number"
          min={1}
          max={168}
          value={waitlistOfferHours}
          onChange={(e) => setWaitlistOfferHours(e.target.value)}
        />
      </label>
      <div className="grid gap-3 rounded-xl border bg-muted/20 p-4">
        <div className="flex items-start gap-2.5">
          <Checkbox
            id="event-is-private"
            checked={isPrivate}
            onCheckedChange={(checked) => setIsPrivate(checked === true)}
          />
          <div className="grid gap-0.5">
            <label htmlFor="event-is-private" className="cursor-pointer font-medium">
              Acara privat (khusus undangan)
            </label>
            <p className="text-xs text-muted-foreground">
              Disembunyikan dari agenda publik dan hanya dapat didaftari dengan tautan atau kode
              undangan.
            </p>
          </div>
        </div>
        <div className="flex items-start gap-2.5">
          <Checkbox
            id="event-require-approval"
            checked={requireApproval}
            onCheckedChange={(checked) => setRequireApproval(checked === true)}
          />
          <div className="grid gap-0.5">
            <label htmlFor="event-require-approval" className="cursor-pointer font-medium">
              Wajib persetujuan admin
            </label>
            <p className="text-xs text-muted-foreground">
              Pendaftar masuk status menunggu dan tiket QR hanya terbit setelah disetujui panitia.
            </p>
          </div>
        </div>
        <div className="flex items-start gap-2.5">
          <Checkbox
            id="event-allow-reentry"
            checked={allowReentry}
            onCheckedChange={(checked) => setAllowReentry(checked === true)}
          />
          <div className="grid gap-0.5">
            <label htmlFor="event-allow-reentry" className="cursor-pointer font-medium">
              Izinkan masuk kembali (re-entry)
            </label>
            <p className="text-xs text-muted-foreground">
              Peserta yang sudah check-out dapat melakukan check-in ulang dengan tiket yang sama.
            </p>
          </div>
        </div>
      </div>
      <fieldset className="grid min-w-0 gap-4 border-y py-5 sm:grid-cols-2">
        <label>
          Zona waktu
          <select {...form.field('timezone')}>
            {options.map((zone) => (
              <option key={zone.name} value={zone.name}>
                {zone.label}
              </option>
            ))}
          </select>
        </label>
        <label>
          Acara dimulai
          <Input required type="datetime-local" {...form.field('starts_at')} />
        </label>
        <label>
          Pendaftaran dibuka
          <Input required type="datetime-local" {...form.field('registration_opens_at')} />
        </label>
        <label>
          Pendaftaran ditutup
          <Input required type="datetime-local" {...form.field('registration_closes_at')} />
        </label>
      </fieldset>
      <RichTextEditor value={descriptionHtml} onChange={setDescriptionHtml} />
      <EventConsumptionSettings
        enabled={consumptionEnabled}
        portionsPerPerson={consumptionPortions}
        fieldKey={consumptionFieldKey}
        note={consumptionNote}
        onEnabledChange={setConsumptionEnabled}
        onPortionsChange={setConsumptionPortions}
        onFieldKeyChange={setConsumptionFieldKey}
        onNoteChange={setConsumptionNote}
      />
      <EventCustomizationFields
        themeColor={themeColor}
        ctaText={ctaText}
        extraLinks={extraLinks}
        ticketHolderInfo={ticketHolderInfo}
        onThemeColorChange={setThemeColor}
        onCtaTextChange={setCtaText}
        onExtraLinksChange={setExtraLinks}
        onTicketHolderInfoChange={setTicketHolderInfo}
      />
      <label>
        Status acara
        <select {...form.field('status')} disabled={isLifecycleLocked}>
          <option value="draft" disabled={hasRegistrations}>
            Draf
          </option>
          <option value="published">Terbit</option>
          <option value="closed">Pendaftaran ditutup</option>
          {event?.status === 'cancelled' && <option value="cancelled">Dibatalkan</option>}
          {event?.status === 'archived' && <option value="archived">Diarsipkan</option>}
        </select>
        {isLifecycleLocked && (
          <span className="text-xs font-normal text-muted-foreground">
            Status acara dibatalkan atau diarsipkan tidak dapat diubah dari formulir ini.
          </span>
        )}
      </label>
      {(validation || save.error) && (
        <p role="alert" className="text-destructive">
          {validation || axiosErrorMessage(save.error)}
        </p>
      )}
      <Button type="submit" size="lg" disabled={save.isPending}>
        {save.isPending ? 'Menyimpan…' : submitLabel}
      </Button>
    </form>
  )
}
