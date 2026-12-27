import {
  IconCalendarEvent,
  IconDoorEnter,
  IconExternalLink,
  IconMapPin,
  IconMicrophone,
} from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useLocation } from '@tanstack/react-router'
import { useEffect, useRef, useState } from 'react'

import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'
import { collectVisibleAnswers, type FormAnswers } from '@/lib/form-rules'
import { isSafeHttpsUrl, resolveCtaText, resolveThemeColor } from '@/lib/event-customization'
import { isSafeGoogleMapsUrl } from '@/lib/maps-url'

import { DynamicFormFields } from './DynamicFormFields'
import { registrationState, schedule } from './event-time'
import { EventDescription } from './EventDescription'
import { EventRundown } from './EventRundown'
import { FamilyMembersField } from './FamilyMembersField'
import { FamilyTicketsView } from './FamilyTicketsView'
import { LoadState, PublicShell } from './public-shell'
import { SessionAreaSelector } from './SessionAreaSelector'
import { TicketView } from './ticket-view'
import { usePublicUser } from './use-public-user'

const primary =
  'inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl bg-[#086451] px-4 py-3 font-bold text-white hover:bg-[#065343] disabled:cursor-wait disabled:opacity-60'
const secondary =
  'block w-full cursor-pointer py-2 text-center text-sm font-bold text-[#086451] underline-offset-4 hover:underline disabled:opacity-60'
const field =
  'mt-1.5 block w-full rounded-xl border border-[#c8d6d1] bg-white px-3.5 py-3 text-base font-normal outline-none focus:border-[#086451] focus:ring-2 focus:ring-[#086451]/20'

export function PublicEventPage({ slug }: { slug: string }) {
  const profile = useOrganizer()
  const detail = useQuery(publicEventQueries.detail(slug))
  const hash = useLocation({ select: (location) => location.hash })
  const event = detail.data
  const missing =
    (detail.error as { response?: { status: number } } | null)?.response?.status === 404
  useRecordEventView(event?.slug, event?.status)

  return (
    <PublicShell detail>
      <title>{(event?.title ?? 'Detail acara') + ' · ' + profile.app_name}</title>
      {!event ? (
        <LoadState
          pending={detail.isPending}
          missing={missing}
          retry={() => void detail.refetch()}
        />
      ) : (
        <div className="grid items-start gap-6 lg:grid-cols-[1.2fr_1fr] lg:gap-12">
          <section>
            <div className="relative isolate flex min-h-52 items-end overflow-hidden rounded-3xl bg-[#073b36] p-6 sm:min-h-72 sm:p-9">
              <img
                src={event.banner_url || '/mosque.webp'}
                alt=""
                className="absolute inset-0 -z-20 size-full object-cover"
              />
              <div className="absolute inset-0 -z-10 bg-linear-to-t from-[#032924]/95 to-[#032924]/15" />
              <h1 className="text-3xl leading-tight font-extrabold tracking-tight wrap-anywhere text-white sm:text-4xl">
                {event.title}
              </h1>
            </div>
            <dl className="mt-6 grid gap-4 text-[#215247] sm:px-2">
              {[
                { Icon: IconCalendarEvent, label: 'Waktu', value: schedule(event) },
                { Icon: IconMapPin, label: 'Lokasi', value: event.location },
                { Icon: IconDoorEnter, label: 'Pintu masuk', value: event.gate },
                { Icon: IconMicrophone, label: 'Pemateri', value: event.speaker },
              ].map(
                ({ Icon, label, value }) =>
                  value && (
                    <div key={label} className="grid grid-cols-[auto_1fr] gap-x-3">
                      <Icon size={21} className="row-span-2 mt-0.5" aria-hidden />
                      <dt className="text-sm text-[#526c66]">{label}</dt>
                      <dd className="font-bold wrap-anywhere">
                        {value}
                        {label === 'Lokasi' &&
                          event.location_maps_url &&
                          isSafeGoogleMapsUrl(event.location_maps_url) && (
                            <a
                              href={event.location_maps_url}
                              target="_blank"
                              rel="noopener noreferrer"
                              className="mt-1 flex w-fit items-center gap-1 text-sm font-semibold text-[#086451] underline-offset-4 hover:underline"
                            >
                              <span>Buka di Google Maps</span>
                              <IconExternalLink size={15} aria-hidden />
                            </a>
                          )}
                      </dd>
                    </div>
                  ),
              )}
            </dl>
            <EventDescription html={event.description_html} />
            <EventExtraLinks links={event.extra_links} themeColor={event.theme_color} />
            <EventRundown sessions={event.sessions} timezone={event.timezone} />
          </section>
          <section
            key={hash}
            aria-label="Tiket acara"
            className="min-w-0 space-y-4 rounded-3xl border border-[#dbe5df] bg-white p-5 shadow-[0_8px_30px_#0b342709] sm:p-8"
          >
            <TicketPanel event={event} fragment={new URLSearchParams(hash.replace(/^#/, ''))} />
          </section>
        </div>
      )}
    </PublicShell>
  )
}

function useRecordEventView(slug?: string, status?: PublicEvent['status']) {
  const recordedKey = useRef<string | null>(null)
  const record = useMutation(publicEventQueries.recordView(slug ?? ''))
  const mutate = record.mutate

  useEffect(() => {
    if (!slug || !status || status === 'archived') return
    const day = new Date().toISOString().slice(0, 10)
    const key = `eventin:view:${slug}:${day}`
    if (recordedKey.current === key) return
    if (readSessionFlag(key)) {
      recordedKey.current = key
      return
    }
    recordedKey.current = key
    mutate(undefined, {
      onSuccess: () => writeSessionFlag(key),
    })
  }, [slug, status, mutate])
}

function readSessionFlag(key: string): boolean {
  try {
    return window.sessionStorage.getItem(key) === '1'
  } catch {
    return false
  }
}

function writeSessionFlag(key: string) {
  try {
    window.sessionStorage.setItem(key, '1')
  } catch {
    // Ignore storage errors (private browsing, quota).
  }
}

function RequestError({ error }: { error: unknown }) {
  if (!error) return null
  const status = (error as { response?: { status: number } }).response?.status
  const fallback =
    status && status < 500
      ? axiosErrorMessage(error)
      : 'Permintaan gagal. Periksa koneksi dan coba lagi.'
  const message = status === 429 ? 'Terlalu banyak permintaan. Coba lagi sebentar.' : fallback
  return (
    <p role="alert" className="rounded-lg bg-[#fff0ea] p-3 text-sm text-[#982e10]">
      {message}
    </p>
  )
}

function TicketPanel({ event, fragment }: { event: PublicEvent; fragment: URLSearchParams }) {
  const token = fragment.get('ticket')
  const recovery = fragment.get('recover')
  const initialMode = recovery ? 'confirm' : 'register'
  const [mode, setMode] = useState(token ? 'preview' : initialMode)
  const [answers, setAnswers] = useState<FormAnswers>({})
  const [extraMembers, setExtraMembers] = useState<string[]>([])
  const [sessionId, setSessionId] = useState('')
  const [area, setArea] = useState<'' | 'ikhwan' | 'akhwat'>('')
  const formFields = event.form_fields ?? []
  const user = usePublicUser()
  const registration = useMutation(publicEventQueries.register(event.slug))
  const familyRegistration = useMutation(publicEventQueries.registerFamily(event.slug))
  const request = useMutation(publicEventQueries.request(event.slug))
  const replacement = useMutation(publicEventQueries.replace(event.slug))
  const ticket = registration.data ?? replacement.data
  const familyBatch = familyRegistration.data
  const state = registrationState(event)
  const cancelled = event.status === 'cancelled'
  const recovering = mode === 'request'
  const busy = registration.isPending || familyRegistration.isPending || request.isPending
  const open = state === 'Terbuka'
  const remainingSeats = Math.max(event.capacity - event.registered, 0)
  const familyEnabled =
    Boolean(event.allow_family_registration) && (event.max_tickets_per_contact ?? 1) > 1
  const maxAdditionalMembers = familyEnabled
    ? Math.max(0, Math.min(event.max_tickets_per_contact ?? 1, remainingSeats) - 1)
    : 0
  const attendee = useTextForm(
    { name: user?.name ?? '', email: user?.email ?? '', phone: '' },
    (values) => {
      if (busy || cancelled) return
      const email = values.email.trim()
      if (recovering) {
        request.mutate(email)
        return
      }
      if (!open) return
      const cleanAnswers = collectVisibleAnswers(formFields, answers)
      const mainName = values.name.trim()
      const cleanPhone = values.phone.trim()
      if (familyEnabled && extraMembers.length > 0) {
        familyRegistration.mutate({
          email,
          phone: cleanPhone,
          members: [mainName, ...extraMembers.map((m) => m.trim())],
          session_id: sessionId || null,
          area: event.enable_area_quota ? area : '',
          answers: cleanAnswers,
        })
        return
      }
      registration.mutate({
        name: mainName,
        email,
        phone: cleanPhone,
        session_id: sessionId || null,
        area: event.enable_area_quota ? area : '',
        answers: cleanAnswers,
      })
    },
  )
  if (cancelled)
    return (
      <>
        <h2 className="text-2xl font-extrabold tracking-tight text-[#982e10]">Acara dibatalkan</h2>
        <p className="text-sm text-[#526c66]">
          Pendaftaran dan check-in untuk acara ini telah dihentikan.
        </p>
        {event.cancel_reason && (
          <p className="rounded-lg bg-[#fff0ea] p-3 text-sm text-[#982e10] wrap-anywhere">
            {event.cancel_reason}
          </p>
        )}
      </>
    )
  if (familyBatch) return <FamilyTicketsView batch={familyBatch} />
  if (ticket) return <TicketView ticket={ticket} />
  if (mode === 'preview' && token)
    return (
      <TicketPreview
        event={event}
        token={token}
        code={fragment.get('code') ?? ''}
        onRequest={() => setMode('request')}
      />
    )

  if (mode === 'confirm' && recovery)
    return (
      <>
        <h2 className="text-2xl font-extrabold">Ganti tiket?</h2>
        <p>Setelah dikonfirmasi, QR dan kode masuk lama akan kedaluwarsa.</p>
        <RequestError error={replacement.error} />
        <button
          className={primary}
          onClick={() => replacement.mutate(recovery)}
          disabled={replacement.isPending}
        >
          {replacement.isPending ? 'Menyiapkan tiket…' : 'Terbitkan tiket baru'}
        </button>
        <button
          className={secondary}
          disabled={replacement.isPending}
          onClick={() => setMode(replacement.isError ? 'request' : 'register')}
        >
          {replacement.isError ? 'Minta tautan baru' : 'Batal'}
        </button>
      </>
    )

  const opensAt = new Date(event.registration_opens_at).toLocaleString('id-ID', {
    timeZone: event.timezone,
    dateStyle: 'long',
    timeStyle: 'long',
  })
  const accentColor = resolveThemeColor(event.theme_color)
  const registrationTitle = open ? 'Daftar gratis' : state
  const submitLabel = recovering ? 'Kirim tautan pemulihan' : resolveCtaText(event.cta_text)
  function renderRegistration() {
    if (recovering && request.isSuccess)
      return (
        <p role="status">
          Jika email terdaftar dan tiket belum digunakan, tautan penggantian akan dikirim ke email
          Anda. Periksa juga folder spam.
        </p>
      )
    if (recovering || open)
      return (
        <form onSubmit={attendee.onSubmit} className="space-y-4">
          <p className="text-sm text-[#506860]">
            {recovering
              ? 'Masukkan email yang digunakan saat mendaftar.'
              : remainingSeats.toLocaleString('id-ID') +
                ' tempat tersisa · ' +
                (familyEnabled
                  ? `Maks. ${event.max_tickets_per_contact} tiket per email`
                  : 'Satu tiket per email')}
          </p>
          {!recovering && (
            <label className="block text-sm font-bold">
              Nama lengkap
              <input
                className={field}
                {...attendee.field('name')}
                autoComplete="name"
                required
                maxLength={120}
                pattern=".*\S.*"
              />
            </label>
          )}
          <label className="block text-sm font-bold">
            Email
            <input
              className={field}
              type="email"
              {...attendee.field('email')}
              autoComplete="email"
              required
              maxLength={254}
            />
          </label>
          {!recovering && (
            <label className="block text-sm font-bold">
              Nomor WhatsApp <span className="font-normal text-[#526c66]">(opsional)</span>
              <input
                className={field}
                type="tel"
                {...attendee.field('phone')}
                autoComplete="tel"
                maxLength={30}
              />
            </label>
          )}
          {!recovering && (
            <SessionAreaSelector
              event={event}
              sessionId={sessionId}
              area={area}
              inputClassName={field}
              onSessionChange={setSessionId}
              onAreaChange={setArea}
            />
          )}
          {!recovering && familyEnabled && maxAdditionalMembers > 0 && (
            <FamilyMembersField
              members={extraMembers}
              maxAdditional={maxAdditionalMembers}
              inputClassName={field}
              onChange={setExtraMembers}
            />
          )}
          {!recovering && formFields.length > 0 && (
            <DynamicFormFields
              fields={formFields}
              answers={answers}
              onChange={(key, value) => setAnswers((prev) => ({ ...prev, [key]: value }))}
            />
          )}
          <RequestError
            error={recovering ? request.error : (familyRegistration.error ?? registration.error)}
          />
          <button className={primary} style={{ backgroundColor: accentColor }} disabled={busy}>
            {busy ? 'Memproses…' : submitLabel}
          </button>
        </form>
      )
    return (
      <p className="text-sm text-[#526c66]">
        {state === 'Segera dibuka'
          ? 'Pendaftaran dibuka pada ' + opensAt + '.'
          : 'Pendaftaran untuk acara ini sudah ditutup.'}
      </p>
    )
  }
  return (
    <>
      <h2 className="text-2xl font-extrabold tracking-tight">
        {recovering ? 'Pulihkan tiket' : registrationTitle}
      </h2>
      {renderRegistration()}
      <button
        type="button"
        className={secondary}
        disabled={busy}
        onClick={() => {
          setMode(recovering ? 'register' : 'request')
          request.reset()
          registration.reset()
          familyRegistration.reset()
        }}
      >
        {recovering ? 'Kembali ke acara' : 'Sudah mendaftar? Pulihkan tiket'}
      </button>
    </>
  )
}

function EventExtraLinks({
  links,
  themeColor,
}: {
  links?: PublicEvent['extra_links']
  themeColor?: string
}) {
  const safeLinks = (links ?? []).filter((link) => link.label.trim() && isSafeHttpsUrl(link.url))
  if (safeLinks.length === 0) return null
  const accentColor = resolveThemeColor(themeColor)
  return (
    <section className="mt-6 space-y-2.5 sm:px-2" aria-label="Informasi tambahan">
      <h2 className="text-sm font-bold text-[#526c66]">Informasi tambahan</h2>
      <ul className="grid gap-2">
        {safeLinks.map((link, index) => (
          <li key={`${link.url}-${index}`}>
            <a
              href={link.url}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1.5 font-semibold underline-offset-4 hover:underline"
              style={{ color: accentColor }}
            >
              <span className="wrap-anywhere">{link.label}</span>
              <IconExternalLink size={15} className="shrink-0" aria-hidden />
            </a>
          </li>
        ))}
      </ul>
    </section>
  )
}

function TicketPreview({
  event,
  token,
  code,
  onRequest,
}: {
  event: PublicEvent
  token: string
  code: string
  onRequest: () => void
}) {
  const preview = useQuery(publicEventQueries.preview(event.slug, token))
  if (preview.isPending) return <p role="status">Memuat tiket…</p>
  if (preview.data)
    return (
      <TicketView
        ticket={{
          event,
          code,
          token,
          name: preview.data.name,
          qr: preview.data.qr,
          ticket_holder_info: preview.data.ticket_holder_info,
          session_title: preview.data.session_title,
          area: preview.data.area,
          gate: preview.data.gate,
          rsvp_status: preview.data.rsvp_status,
          rsvp_updated_at: preview.data.rsvp_updated_at,
          checked_at: preview.data.checked_at,
        }}
      />
    )
  return (
    <>
      <RequestError error={preview.error} />
      <button className={primary} onClick={() => void preview.refetch()}>
        Coba lagi
      </button>
      <button className={secondary} onClick={onRequest}>
        Pulihkan tiket
      </button>
    </>
  )
}
