import { useEffect, useRef, useState, type FormEvent } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useEventSave } from '@/hooks/use-event-save'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventStatus, ManagedEvent } from '@/lib/api/models/admin-event'
import {
  buildEventPayload,
  initialEventSnapshot,
  slugFromTitle,
  timezoneOptions,
  type EventExtras,
  type EventFormSnapshot,
} from '@/lib/event-editor'

import { AreaQuotaFields } from './AreaQuotaFields'
import { EventBannerField } from './EventBannerField'
import { EventCompactSettings } from './EventCompactSettings'
import { EventConsumptionSettings } from './EventConsumptionSettings'
import { EventCustomizationFields } from './EventCustomizationFields'
import { LocationDirectoryPicker, SpeakerDirectoryPicker } from './EventDirectoryPickers'
import { EventInfoFields } from './EventInfoFields'
import { EventScheduleFields } from './EventScheduleFields'
import { RichTextEditor } from './RichTextEditor'

/** "stay" saves a server draft and keeps editing (e.g. to add a poster); "final" applies the chosen status. */
export type EventSaveIntent = 'stay' | 'final'

interface EventFormProps {
  event?: ManagedEvent
  /** Restored local draft for a new event. */
  draft?: EventFormSnapshot
  /** Called with every user change, for local autosave. */
  onSnapshotChange?: (snapshot: EventFormSnapshot) => void
  onSaved?: (saved: ManagedEvent, intent: EventSaveIntent, meta: { isLatest: boolean }) => void
}

function submitLabel(isEdit: boolean, hasId: boolean) {
  if (isEdit) return 'Simpan perubahan'
  return hasId ? 'Simpan & buka acara' : 'Buat acara'
}

export default function EventForm({ event, draft, onSnapshotChange, onSaved }: EventFormProps) {
  const options = timezoneOptions(event)
  const [init] = useState(() => draft ?? initialEventSnapshot(event))
  const [extras, setExtras] = useState<EventExtras>(init.extras)
  const set =
    <K extends keyof EventExtras>(key: K) =>
    (value: EventExtras[K]) =>
      setExtras((prev) => ({ ...prev, [key]: value }))
  const [validation, setValidation] = useState('')
  const intent = useRef<EventSaveIntent>('final')
  const save = useEventSave(event)
  const current = save.current
  const hasRegistrations = Boolean(current?.registered)
  const isLifecycleLocked = current?.status === 'cancelled' || current?.status === 'archived'
  const { slug, customSlug } = extras

  const form = useTextForm(init.fields, (values) => {
    const result = buildEventPayload({ fields: values, extras }, options, current)
    setValidation(result.error ?? '')
    if (!result.body) return
    const stay = intent.current === 'stay'
    const submittedRev = snapshotRev.current
    // A server draft is never published by the "save and continue" path.
    const body = stay ? { ...result.body, status: 'draft' as EventStatus } : result.body
    save.submit(body, (saved) => {
      const isLatest = submittedRev === snapshotRev.current
      if (stay) {
        toast.success(
          isLatest
            ? 'Draf tersimpan di server'
            : 'Draf tersimpan, ada perubahan baru belum disimpan',
        )
      } else {
        toast.success(
          isLatest ? 'Acara disimpan' : 'Acara disimpan, ada perubahan baru belum disimpan',
        )
      }
      onSaved?.(saved, stay ? 'stay' : 'final', { isLatest })
    })
  })

  const snapshotJson = JSON.stringify({ fields: form.values, extras })
  const lastSnapshot = useRef(snapshotJson)
  const snapshotRev = useRef(0)
  useEffect(() => {
    // Only real edits are reported, so mounting never writes an empty draft.
    if (snapshotJson === lastSnapshot.current) return
    lastSnapshot.current = snapshotJson
    snapshotRev.current += 1
    onSnapshotChange?.(JSON.parse(snapshotJson) as EventFormSnapshot)
  }, [snapshotJson, onSnapshotChange])

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    const submitter = (e.nativeEvent as SubmitEvent).submitter as HTMLElement | null
    intent.current = submitter?.dataset.intent === 'stay' ? 'stay' : 'final'
    form.onSubmit(e)
  }

  return (
    <form
      onSubmit={handleSubmit}
      className="@container flex w-full max-w-full min-w-0 flex-col gap-5 [&_label]:grid [&_label]:min-w-0 [&_label]:gap-1.5 [&_label]:text-sm [&_label]:font-medium"
    >
      {/* Sits below the app header (h-14, h-12 when the sidebar is collapsed to icons). */}
      <div className="sticky top-14 z-10 flex flex-wrap items-center justify-between gap-3 rounded-t-xl border-b bg-card/95 px-4 py-3 backdrop-blur-sm group-has-data-[collapsible=icon]/sidebar-wrapper:top-12 sm:px-5">
        <div className="min-w-0">
          <h2 className="truncate text-sm font-semibold">
            {event ? 'Edit informasi acara' : 'Informasi acara baru'}
          </h2>
          <p className="text-xs text-muted-foreground">
            {event
              ? 'Perubahan tampil di halaman publik setelah disimpan.'
              : 'Lengkapi data utama lalu simpan untuk membuka pendaftaran.'}
          </p>
        </div>
        <Button type="submit" size="sm" disabled={save.isPending}>
          {save.isPending ? 'Menyimpan…' : submitLabel(Boolean(event), Boolean(current))}
        </Button>
      </div>

      {(validation || save.error) && (
        <p
          role="alert"
          className="mx-4 rounded-lg border border-destructive/40 whitespace-pre-line break-words sm:mx-5 bg-destructive/5 px-3 py-2 text-sm text-destructive"
        >
          {validation || axiosErrorMessage(save.error)}
        </p>
      )}

      {/* Columns follow the form's own width, not the viewport, so the sidebar cannot squeeze them. */}
      <div className="grid grid-cols-[minmax(0,1fr)] gap-5 px-4 pb-6 sm:px-5 @[60rem]:grid-cols-[minmax(0,1fr)_320px] @[60rem]:items-start">
        <div className="@container flex min-w-0 flex-col gap-5">
          <div className="grid grid-cols-[minmax(0,1fr)] gap-4 @xl:grid-cols-2">
            <label>
              Judul acara
              <Input
                required
                {...form.field('title')}
                placeholder="Kajian Ahad Pagi"
                onChange={(e) => {
                  form.setValue('title', e.target.value)
                  if (!customSlug) set('slug')(slugFromTitle(e.target.value))
                }}
              />
            </label>
            <label>
              Alamat halaman acara
              <div className="flex min-w-0 items-center gap-1.5">
                <span className="shrink-0 text-sm text-muted-foreground">/e/</span>
                <Input
                  className="min-w-0"
                  required
                  value={hasRegistrations ? current?.slug : slug}
                  readOnly={hasRegistrations}
                  maxLength={100}
                  onChange={(e) => {
                    setExtras((prev) => ({
                      ...prev,
                      customSlug: true,
                      slug: e.target.value.toLowerCase(),
                    }))
                  }}
                  pattern="[a-z0-9]+(-[a-z0-9]+)*"
                  title="Gunakan huruf kecil, angka, dan tanda hubung."
                  placeholder="kajian-ahad-pagi"
                />
              </div>
              {current && !hasRegistrations && slug !== current.slug && (
                <span className="text-xs font-normal text-warning">
                  Mengubah alamat akan memutus tautan lama.
                </span>
              )}
            </label>
          </div>

          <div className="grid grid-cols-[minmax(0,1fr)] gap-4 @xl:grid-cols-2">
            <div className="grid min-w-0 content-start gap-1.5">
              <span className="text-sm font-medium">Pemateri (opsional)</span>
              <SpeakerDirectoryPicker
                speakerId={extras.speakerId}
                inputProps={form.field('speaker')}
                onSelect={(nextId, displayName) => {
                  set('speakerId')(nextId)
                  if (displayName) form.setValue('speaker', displayName)
                }}
              />
            </div>
            <div className="grid min-w-0 content-start gap-1.5">
              <span className="text-sm font-medium">Lokasi</span>
              <LocationDirectoryPicker
                locationId={extras.locationId}
                inputProps={form.field('location')}
                onSelect={(nextId, name, defaultGate) => {
                  set('locationId')(nextId)
                  if (name) form.setValue('location', name)
                  if (defaultGate && !form.field('gate').value.trim()) {
                    form.setValue('gate', defaultGate)
                  }
                }}
              />
            </div>
          </div>

          <EventInfoFields
            subtitle={extras.subtitle}
            organizerName={extras.organizerName}
            price={extras.price}
            onSubtitleChange={set('subtitle')}
            onOrganizerNameChange={set('organizerName')}
            onPriceChange={set('price')}
          />

          <RichTextEditor value={extras.descriptionHtml} onChange={set('descriptionHtml')} />

          <EventScheduleFields
            options={options}
            timezone={form.values.timezone}
            onTimezoneChange={(value) => form.setValue('timezone', value)}
            startsAtField={form.field('starts_at')}
            opensAtField={form.field('registration_opens_at')}
            closesAtField={form.field('registration_closes_at')}
            hijriDate={extras.hijriDate}
            endTimeLabel={extras.endTimeLabel}
            onHijriDateChange={set('hijriDate')}
            onEndTimeLabelChange={set('endTimeLabel')}
          />

          <EventConsumptionSettings
            enabled={extras.consumptionEnabled}
            portionsPerPerson={extras.consumptionPortions}
            fieldKey={extras.consumptionFieldKey}
            note={extras.consumptionNote}
            onEnabledChange={set('consumptionEnabled')}
            onPortionsChange={set('consumptionPortions')}
            onFieldKeyChange={set('consumptionFieldKey')}
            onNoteChange={set('consumptionNote')}
          />
          <EventCustomizationFields
            themeColor={extras.themeColor}
            ctaText={extras.ctaText}
            extraLinks={extras.extraLinks}
            ticketHolderInfo={extras.ticketHolderInfo}
            onThemeColorChange={set('themeColor')}
            onCtaTextChange={set('ctaText')}
            onExtraLinksChange={set('extraLinks')}
            onTicketHolderInfoChange={set('ticketHolderInfo')}
          />
        </div>

        <aside className="@container flex min-w-0 flex-col gap-4">
          <EventBannerField
            event={current}
            onChange={save.replace}
            pendingAction={
              <div className="grid gap-2">
                <Button
                  type="submit"
                  variant="outline"
                  size="sm"
                  data-intent="stay"
                  disabled={save.isPending}
                >
                  Simpan draf &amp; lanjutkan
                </Button>
                <p className="text-xs text-muted-foreground">
                  Lengkapi data wajib, lalu simpan sebagai draf (belum terbit) untuk mengunggah
                  poster. Status pilihan Anda berlaku saat menekan {submitLabel(false, false)}.
                </p>
              </div>
            }
          />

          <section className="grid gap-3 rounded-xl border bg-muted/15 p-3.5">
            <h3 className="text-sm font-medium">Gerbang &amp; kuota</h3>
            <div className="grid grid-cols-[minmax(0,1fr)] gap-3 @md:grid-cols-2">
              <label>
                Gerbang (opsional)
                <Input {...form.field('gate')} placeholder="Contoh: Pintu Utama" />
              </label>
              <label>
                Kuota peserta
                <Input
                  required
                  type="number"
                  {...form.field('capacity')}
                  min={Math.max(1, current?.registered ?? 0)}
                />
              </label>
              <label>
                Batas klaim daftar tunggu (jam)
                <Input
                  required
                  type="number"
                  min={1}
                  max={168}
                  value={extras.waitlistOfferHours}
                  onChange={(e) => set('waitlistOfferHours')(e.target.value)}
                />
              </label>
              <label>
                Status acara
                <Select
                  value={form.values.status}
                  onValueChange={(value) => form.setValue('status', value as EventStatus)}
                  disabled={isLifecycleLocked}
                >
                  <SelectTrigger size="lg" className="font-normal">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="draft" disabled={hasRegistrations}>
                      Draf
                    </SelectItem>
                    <SelectItem value="published">Terbit</SelectItem>
                    <SelectItem value="closed">Pendaftaran ditutup</SelectItem>
                    {current?.status === 'cancelled' && (
                      <SelectItem value="cancelled">Dibatalkan</SelectItem>
                    )}
                    {current?.status === 'archived' && (
                      <SelectItem value="archived">Diarsipkan</SelectItem>
                    )}
                  </SelectContent>
                </Select>
                {isLifecycleLocked && (
                  <span className="text-xs font-normal text-muted-foreground">
                    Status dibatalkan atau diarsipkan tidak dapat diubah dari formulir ini.
                  </span>
                )}
              </label>
            </div>
          </section>

          <AreaQuotaFields
            enabled={extras.enableAreaQuota}
            ikhwanCapacity={extras.ikhwanCapacity}
            akhwatCapacity={extras.akhwatCapacity}
            ikhwanGate={extras.ikhwanGate}
            akhwatGate={extras.akhwatGate}
            onEnabledChange={set('enableAreaQuota')}
            onIkhwanCapacityChange={set('ikhwanCapacity')}
            onAkhwatCapacityChange={set('akhwatCapacity')}
            onIkhwanGateChange={set('ikhwanGate')}
            onAkhwatGateChange={set('akhwatGate')}
          />

          <EventCompactSettings
            allowFamily={extras.allowFamily}
            maxTicketsPerContact={extras.maxTicketsPerContact}
            isPrivate={extras.isPrivate}
            isSeries={extras.isSeries}
            requireApproval={extras.requireApproval}
            allowReentry={extras.allowReentry}
            requirePhone={extras.requirePhone}
            onRequirePhoneChange={set('requirePhone')}
            onAllowFamilyChange={set('allowFamily')}
            onMaxTicketsChange={set('maxTicketsPerContact')}
            onIsPrivateChange={set('isPrivate')}
            onIsSeriesChange={set('isSeries')}
            onRequireApprovalChange={set('requireApproval')}
            onAllowReentryChange={set('allowReentry')}
          />
        </aside>
      </div>
    </form>
  )
}
