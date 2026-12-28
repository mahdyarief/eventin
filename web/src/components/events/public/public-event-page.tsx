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
import { useOrganizer } from '@/lib/api/queries/organizer'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'
import { collectVisibleAnswers, type FormAnswers } from '@/lib/form-rules'
import { resolveCtaText, resolveThemeColor } from '@/lib/event-customization'
import { formatHijriDate } from '@/lib/hijri-date'
import { isSafeGoogleMapsUrl } from '@/lib/maps-url'

import { DynamicFormFields } from './DynamicFormFields'
import { registrationState, schedule } from './event-time'
import { EventDescription } from './EventDescription'
import { EventExtraLinks, EventSeriesLink } from './EventExtraLinks'
import { EventRundown } from './EventRundown'
import { FamilyMembersField, type FamilyMemberDraft } from './FamilyMembersField'
import { FamilyTicketsView } from './FamilyTicketsView'
import { InviteCodeField } from './InviteCodeField'
import { PendingApprovalView } from './PendingApprovalView'
import { LoadState, PublicShell } from './public-shell'
import { SessionAreaSelector } from './SessionAreaSelector'
import { TicketView } from './ticket-view'
import { RequestError, TicketPreview } from './TicketPreview'
import { usePublicUser } from './use-public-user'
import { WaitlistClaimView } from './WaitlistClaimView'
import { WaitlistJoinForm } from './WaitlistJoinForm'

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
  const hijriDate = event ? formatHijriDate(event.starts_at, event.timezone) : ''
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
                        {label === 'Waktu' && hijriDate && (
                          <span className="mt-0.5 block text-sm font-medium text-[#477d70]">
                            {hijriDate}
                          </span>
                        )}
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
            <EventSeriesLink series={event.series} />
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
    mutate(undefined, { onSuccess: () => writeSessionFlag(key) })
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
    /* ignore storage errors */
  }
}

function resolveInitialTicketMode(
  token: string | null,
  waitlistToken: string | null,
  recovery: string | null,
) {
  if (token) return 'preview'
  if (waitlistToken) return 'waitlist'
  if (recovery) return 'confirm'
  return 'register'
}

function TicketPanel({ event, fragment }: { event: PublicEvent; fragment: URLSearchParams }) {
  const token = fragment.get('ticket')
  const recovery = fragment.get('recover')
  const waitlistToken = fragment.get('waitlist')
  const inviteToken = fragment.get('invite') ?? ''
  const [mode, setMode] = useState(() => resolveInitialTicketMode(token, waitlistToken, recovery))
  const [answers, setAnswers] = useState<FormAnswers>({})
  const [extraMembers, setExtraMembers] = useState<FamilyMemberDraft[]>([])
  const [sessionId, setSessionId] = useState('')
  const [area, setArea] = useState<'' | 'ikhwan' | 'akhwat'>('')
  const [inviteCode, setInviteCode] = useState('')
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
  const remainingSeats = Math.max(
    event.capacity - event.registered - (event.waitlist_offered ?? 0),
    0,
  )
  const full = state === 'Kuota penuh'
  const familyEnabled =
    Boolean(event.allow_family_registration) && (event.max_tickets_per_contact ?? 1) > 1
  const maxAdditionalMembers = familyEnabled
    ? Math.max(0, Math.min(event.max_tickets_per_contact ?? 1, remainingSeats) - 1)
    : 0
  const seatShortage = familyEnabled ? Math.max(0, extraMembers.length - maxAdditionalMembers) : 0
  const attendee = useTextForm(
    { name: user?.name ?? '', email: user?.email ?? '', phone: '' },
    (values) => {
      if (busy || cancelled) return
      const email = values.email.trim()
      if (recovering) {
        request.mutate(email)
        return
      }
      if (!open || seatShortage > 0) return
      const cleanAnswers = collectVisibleAnswers(formFields, answers)
      const mainName = values.name.trim()
      const cleanPhone = values.phone.trim()
      if (familyEnabled && extraMembers.length > 0) {
        const mainArea = event.enable_area_quota ? area : ''
        const memberItems = [
          { name: mainName, area: mainArea },
          ...extraMembers.map((m) => ({
            name: m.name.trim(),
            area: event.enable_area_quota ? m.area || area : '',
          })),
        ]
        familyRegistration.mutate({
          email,
          phone: cleanPhone,
          members: memberItems.map((m) => m.name),
          member_items: event.enable_area_quota ? memberItems : undefined,
          session_id: sessionId || null,
          area: mainArea,
          invite_code: inviteToken ? '' : inviteCode.trim(),
          invite_token: inviteToken,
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
        invite_code: inviteToken ? '' : inviteCode.trim(),
        invite_token: inviteToken,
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
  if (familyBatch?.pending_approval)
    return (
      <PendingApprovalView
        eventTitle={event.title}
        names={familyBatch.tickets.map((t) => t.name ?? '')}
        onBack={() => familyRegistration.reset()}
      />
    )
  if (familyBatch) return <FamilyTicketsView batch={familyBatch} />
  if (ticket?.pending_approval)
    return (
      <PendingApprovalView
        eventTitle={event.title}
        names={ticket.name ? [ticket.name] : []}
        onBack={() => registration.reset()}
      />
    )
  if (ticket) return <TicketView ticket={ticket} />
  if (mode === 'preview' && token)
    return (
      <TicketPreview
        event={event}
        token={token}
        code={fragment.get('code') ?? ''}
        primaryClassName={primary}
        secondaryClassName={secondary}
        onRequest={() => setMode('request')}
      />
    )

  if (mode === 'waitlist' && waitlistToken)
    return (
      <WaitlistClaimView
        event={event}
        token={waitlistToken}
        primaryClassName={primary}
        secondaryClassName={secondary}
        onBack={() => setMode('register')}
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
          {!recovering && (event.is_private || inviteToken) && (
            <InviteCodeField
              slug={event.slug}
              required={Boolean(event.is_private)}
              code={inviteCode}
              token={inviteToken}
              inputClassName={field}
              onCodeChange={setInviteCode}
            />
          )}
          {!recovering && (
            <SessionAreaSelector
              event={event}
              sessionId={sessionId}
              area={area}
              onSessionChange={setSessionId}
              onAreaChange={setArea}
            />
          )}
          {!recovering &&
            familyEnabled &&
            (maxAdditionalMembers > 0 || extraMembers.length > 0) && (
              <FamilyMembersField
                members={extraMembers}
                maxAdditional={maxAdditionalMembers}
                inputClassName={field}
                enableAreaQuota={Boolean(event.enable_area_quota)}
                defaultArea={area}
                ikhwanFull={
                  event.ikhwan_capacity != null &&
                  event.ikhwan_capacity - (event.ikhwan_registered ?? 0) <= 0
                }
                akhwatFull={
                  event.akhwat_capacity != null &&
                  event.akhwat_capacity - (event.akhwat_registered ?? 0) <= 0
                }
                remainingSeats={remainingSeats}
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
          <button
            className={primary}
            style={{ backgroundColor: accentColor }}
            disabled={busy || (!recovering && seatShortage > 0)}
          >
            {busy ? 'Memproses…' : submitLabel}
          </button>
        </form>
      )
    if (full && !recovering)
      return (
        <WaitlistJoinForm
          event={event}
          defaultName={user?.name ?? ''}
          defaultEmail={user?.email ?? ''}
          primaryClassName={primary}
          inputClassName={field}
          accentColor={accentColor}
        />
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
