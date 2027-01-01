import type { EventDraft, EventLink, EventStatus, ManagedEvent } from '@/lib/api/models/admin-event'
import { EVENT_CUSTOM_LIMITS, isSafeHttpsUrl, themeColorError } from '@/lib/event-customization'
import { mergeKnown } from '@/lib/event-draft-storage'

export interface TimezoneOption {
  name: string
  label: string
  offset: string
}

const ZONES: TimezoneOption[] = [
  { name: 'Asia/Jakarta', label: 'WIB · Jakarta', offset: '+07:00' },
  { name: 'Asia/Makassar', label: 'WITA · Makassar', offset: '+08:00' },
  { name: 'Asia/Jayapura', label: 'WIT · Jayapura', offset: '+09:00' },
]

export type EventTextField =
  | 'title'
  | 'speaker'
  | 'location'
  | 'gate'
  | 'capacity'
  | 'timezone'
  | 'status'
  | 'starts_at'
  | 'registration_opens_at'
  | 'registration_closes_at'

/** Form state outside the native text fields. */
export interface EventExtras {
  slug: string
  customSlug: boolean
  speakerId: string
  locationId: string
  subtitle: string
  organizerName: string
  hijriDate: string
  endTimeLabel: string
  requirePhone: boolean
  price: string
  descriptionHtml: string
  themeColor: string
  ctaText: string
  extraLinks: EventLink[]
  ticketHolderInfo: string
  allowFamily: boolean
  maxTicketsPerContact: string
  waitlistOfferHours: string
  isPrivate: boolean
  isSeries: boolean
  requireApproval: boolean
  allowReentry: boolean
  consumptionEnabled: boolean
  consumptionPortions: string
  consumptionFieldKey: string
  consumptionNote: string
  enableAreaQuota: boolean
  ikhwanCapacity: string
  akhwatCapacity: string
  ikhwanGate: string
  akhwatGate: string
}

/** Everything the event form edits, in raw input form; what the local draft stores. */
export interface EventFormSnapshot {
  fields: Record<EventTextField, string>
  extras: EventExtras
}

/** For events created by another client, show UTC explicitly rather than guessing the browser's zone. */
export function timezoneOptions(event?: ManagedEvent): TimezoneOption[] {
  if (!event || ZONES.some((zone) => zone.name === event.timezone)) return ZONES
  return [...ZONES, { name: 'UTC', label: 'UTC', offset: '+00:00' }]
}

function localTime(zone: string, value?: string) {
  if (!value) return ''
  return new Intl.DateTimeFormat('sv-SE', {
    timeZone: zone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
    .format(new Date(value))
    .replace(' ', 'T')
}

function optionalNumber(value?: number | null) {
  return value != null ? String(value) : ''
}

export function initialEventSnapshot(event?: ManagedEvent): EventFormSnapshot {
  const options = timezoneOptions(event)
  const zone =
    options.find((item) => item.name === event?.timezone) ?? options[event ? options.length - 1 : 0]
  return {
    fields: {
      title: event?.title ?? '',
      speaker: event?.speaker ?? '',
      location: event?.location ?? '',
      gate: event?.gate ?? '',
      capacity: optionalNumber(event?.capacity),
      timezone: zone.name,
      status: event?.status ?? 'draft',
      starts_at: localTime(zone.name, event?.starts_at),
      registration_opens_at: localTime(zone.name, event?.registration_opens_at),
      registration_closes_at: localTime(zone.name, event?.registration_closes_at),
    },
    extras: {
      slug: event?.slug ?? '',
      customSlug: Boolean(event),
      speakerId: event?.speaker_id ?? '',
      locationId: event?.location_id ?? '',
      subtitle: event?.subtitle ?? '',
      organizerName: event?.organizer_name ?? '',
      hijriDate: event?.hijri_date ?? '',
      endTimeLabel: event?.end_time_label ?? '',
      requirePhone: Boolean(event?.require_phone),
      price: String(event?.price ?? 0),
      descriptionHtml: event?.description_html ?? '',
      themeColor: event?.theme_color ?? '',
      ctaText: event?.cta_text ?? '',
      extraLinks: event?.extra_links ?? [],
      ticketHolderInfo: event?.ticket_holder_info ?? '',
      allowFamily: Boolean(event?.allow_family_registration),
      maxTicketsPerContact: String(event?.max_tickets_per_contact ?? 4),
      waitlistOfferHours: String(event?.waitlist_offer_hours ?? 24),
      isPrivate: Boolean(event?.is_private),
      isSeries: Boolean(event?.is_series),
      requireApproval: Boolean(event?.require_approval),
      allowReentry: Boolean(event?.allow_reentry),
      consumptionEnabled: Boolean(event?.consumption_enabled),
      consumptionPortions: String(event?.consumption_portions_per_person ?? 1),
      consumptionFieldKey: event?.consumption_field_key ?? '',
      consumptionNote: event?.consumption_note ?? '',
      enableAreaQuota: Boolean(event?.enable_area_quota),
      ikhwanCapacity: optionalNumber(event?.ikhwan_capacity),
      akhwatCapacity: optionalNumber(event?.akhwat_capacity),
      ikhwanGate: event?.ikhwan_gate ?? '',
      akhwatGate: event?.akhwat_gate ?? '',
    },
  }
}

/** Rebuilds a snapshot from untrusted local storage on top of trusted defaults. */
export function restoreEventSnapshot(raw: unknown): EventFormSnapshot {
  const snapshot = mergeKnown(initialEventSnapshot(), raw)
  const links = snapshot.extras.extraLinks.filter(
    (link): link is EventLink => typeof link?.label === 'string' && typeof link?.url === 'string',
  )
  const zone = ZONES.some((item) => item.name === snapshot.fields.timezone)
  return {
    fields: zone ? snapshot.fields : { ...snapshot.fields, timezone: ZONES[0].name },
    extras: { ...snapshot.extras, extraLinks: links.slice(0, EVENT_CUSTOM_LIMITS.extraLinks) },
  }
}

export function slugFromTitle(title: string) {
  return title
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .slice(0, 100)
    .replace(/^-|-$/g, '')
}

type PayloadResult = { body: EventDraft; error?: undefined } | { error: string; body?: undefined }

/** Blank is null; anything but a whole number from 0 up is NaN. */
function parseOptionalWholeNumber(raw: string) {
  const trimmed = raw.trim()
  if (!trimmed) return null
  const n = Number(trimmed)
  return Number.isInteger(n) && n >= 0 ? n : Number.NaN
}

function isIntInRange(value: number, min: number, max: number) {
  return Number.isInteger(value) && value >= min && value <= max
}

/** First client-side rule the extras break, or '' when they pass. The server still validates. */
function extrasError(extras: EventExtras): string {
  const colorError = themeColorError(extras.themeColor)
  if (extras.descriptionHtml.length > 20000) return 'Deskripsi acara maksimal 20.000 karakter.'
  if (colorError) return colorError
  if (extras.extraLinks.length > EVENT_CUSTOM_LIMITS.extraLinks)
    return `Tautan informasi tambahan maksimal ${EVENT_CUSTOM_LIMITS.extraLinks} item.`
  if (extras.extraLinks.some((link) => !link.label.trim() || !isSafeHttpsUrl(link.url)))
    return 'Setiap tautan tambahan wajib memiliki label dan URL HTTPS yang valid.'
  if (!isIntInRange(Number(extras.waitlistOfferHours || 24), 1, 168))
    return 'Batas waktu klaim daftar tunggu harus antara 1 dan 168 jam.'
  if (extras.allowFamily && !isIntInRange(Number(extras.maxTicketsPerContact), 1, 20))
    return 'Batas tiket per kontak email harus bilangan bulat antara 1 dan 20.'
  if (!isIntInRange(Number(extras.consumptionPortions || 1), 1, 20))
    return 'Jumlah porsi konsumsi per orang harus bilangan bulat antara 1 dan 20.'
  return ''
}

/**
 * Validates a snapshot and converts it into the API payload. Dates are read in
 * the chosen zone's fixed offset; empty or malformed dates are reported, not thrown.
 */
export function buildEventPayload(
  { fields, extras }: EventFormSnapshot,
  options: TimezoneOption[],
  event?: ManagedEvent,
): PayloadResult {
  const field = (name: EventTextField) => fields[name].trim()
  const zone = options.find((item) => item.name === field('timezone'))
  if (!zone) return { error: 'Pilih zona waktu acara.' }
  const date = (name: EventTextField) => new Date(`${field(name)}:00${zone.offset}`)
  const [starts, opens, closes] = (
    ['starts_at', 'registration_opens_at', 'registration_closes_at'] as const
  ).map(date)
  if ([starts, opens, closes].some((d) => Number.isNaN(d.getTime())))
    return { error: 'Lengkapi waktu acara serta waktu pendaftaran dibuka dan ditutup.' }
  if (opens >= closes) return { error: 'Tentukan waktu penutupan setelah pendaftaran dibuka.' }
  const ruleError = extrasError(extras)
  if (ruleError) return { error: ruleError }
  const ikhwanCapacity = extras.enableAreaQuota
    ? parseOptionalWholeNumber(extras.ikhwanCapacity)
    : null
  const akhwatCapacity = extras.enableAreaQuota
    ? parseOptionalWholeNumber(extras.akhwatCapacity)
    : null
  if (Number.isNaN(ikhwanCapacity) || Number.isNaN(akhwatCapacity))
    return { error: 'Kuota area ikhwan dan akhwat harus berupa bilangan bulat non-negatif.' }
  const price = parseOptionalWholeNumber(extras.price) ?? 0
  if (Number.isNaN(price)) return { error: 'HTM harus berupa rupiah bulat, minimal 0.' }

  return {
    body: {
      title: field('title'),
      slug: event?.registered ? event.slug : extras.slug,
      subtitle: extras.subtitle.trim(),
      organizer_name: extras.organizerName.trim(),
      hijri_date: extras.hijriDate.trim(),
      end_time_label: extras.endTimeLabel.trim(),
      require_phone: extras.requirePhone,
      price,
      speaker: field('speaker'),
      speaker_id: extras.speakerId || null,
      location: field('location'),
      location_id: extras.locationId || null,
      gate: field('gate'),
      capacity: Number(field('capacity')),
      enable_area_quota: extras.enableAreaQuota,
      ikhwan_capacity: ikhwanCapacity,
      akhwat_capacity: akhwatCapacity,
      ikhwan_gate: extras.enableAreaQuota ? extras.ikhwanGate.trim() : '',
      akhwat_gate: extras.enableAreaQuota ? extras.akhwatGate.trim() : '',
      allow_family_registration: extras.allowFamily,
      max_tickets_per_contact: extras.allowFamily ? Number(extras.maxTicketsPerContact) : 1,
      waitlist_offer_hours: Number(extras.waitlistOfferHours || 24),
      is_private: extras.isPrivate,
      is_series: extras.isSeries,
      require_approval: extras.requireApproval,
      allow_reentry: extras.allowReentry,
      consumption_enabled: extras.consumptionEnabled,
      consumption_portions_per_person: Number(extras.consumptionPortions || 1),
      consumption_field_key: extras.consumptionFieldKey.trim(),
      consumption_note: extras.consumptionNote.trim(),
      timezone: zone.name,
      starts_at: starts.toISOString(),
      registration_opens_at: opens.toISOString(),
      registration_closes_at: closes.toISOString(),
      status: field('status') as EventStatus,
      description_html: extras.descriptionHtml,
      theme_color: extras.themeColor.trim(),
      cta_text: extras.ctaText.trim(),
      extra_links: extras.extraLinks.map((link) => ({
        label: link.label.trim(),
        url: link.url.trim(),
      })),
      ticket_holder_info: extras.ticketHolderInfo.trim(),
    },
  }
}
