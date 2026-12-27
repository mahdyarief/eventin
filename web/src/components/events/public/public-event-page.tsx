import { useMutation, useQuery } from '@tanstack/react-query'
import { useLocation } from '@tanstack/react-router'
import { IconCalendarEvent, IconDoorEnter, IconMapPin, IconMicrophone } from '@tabler/icons-react'
import { useState, type FormEvent } from 'react'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { LoadState, PublicShell } from './public-shell'
import { registrationState, schedule } from './event-time'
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
                src="/mosque.webp"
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
                      <dd className="font-bold wrap-anywhere">{value}</dd>
                    </div>
                  ),
              )}
            </dl>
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

function RequestError({ error }: { error: unknown }) {
  if (!error) return null
  const status = (error as { response?: { status: number } }).response?.status
  const message =
    status === 429
      ? 'Terlalu banyak permintaan. Coba lagi sebentar.'
      : status && status < 500
        ? axiosErrorMessage(error)
        : 'Permintaan gagal. Periksa koneksi dan coba lagi.'
  return (
    <p role="alert" className="rounded-lg bg-[#fff0ea] p-3 text-sm text-[#982e10]">
      {message}
    </p>
  )
}

function TicketPanel({ event, fragment }: { event: PublicEvent; fragment: URLSearchParams }) {
  const token = fragment.get('ticket')
  const recovery = fragment.get('recover')
  const [mode, setMode] = useState(token ? 'preview' : recovery ? 'confirm' : 'register')
  const user = usePublicUser()
  const [nameInput, setName] = useState<string>()
  const [emailInput, setEmail] = useState<string>()
  const email = emailInput ?? user?.email ?? ''
  const registration = useMutation(publicEventQueries.register(event.slug))
  const request = useMutation(publicEventQueries.request(event.slug))
  const replacement = useMutation(publicEventQueries.replace(event.slug))
  const ticket = registration.data ?? replacement.data
  const state = registrationState(event)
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

  const recovering = mode === 'request'
  const busy = registration.isPending || request.isPending
  const open = state === 'Terbuka'
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (busy) return
    if (recovering) {
      request.mutate(email.trim())
      return
    }
    if (!open) return
    const form = new FormData(e.currentTarget)
    registration.mutate({
      name: String(form.get('name')).trim(),
      email: email.trim(),
      phone: String(form.get('phone')).trim(),
    })
  }
  const opensAt = new Date(event.registration_opens_at).toLocaleString('id-ID', {
    timeZone: event.timezone,
    dateStyle: 'long',
    timeStyle: 'long',
  })
  return (
    <>
      <h2 className="text-2xl font-extrabold tracking-tight">
        {recovering ? 'Pulihkan tiket' : open ? 'Daftar gratis' : state}
      </h2>
      {recovering && request.isSuccess ? (
        <p role="status">
          Jika email terdaftar dan tiket belum digunakan, tautan penggantian akan dikirim ke email
          Anda. Periksa juga folder spam.
        </p>
      ) : recovering || open ? (
        <form onSubmit={submit} className="space-y-4">
          <p className="text-sm text-[#506860]">
            {recovering
              ? 'Masukkan email yang digunakan saat mendaftar.'
              : (event.capacity - event.registered).toLocaleString('id-ID') +
                ' tempat tersisa · Satu tiket per email'}
          </p>
          {!recovering && (
            <label className="block text-sm font-bold">
              Nama lengkap
              <input
                className={field}
                name="name"
                value={nameInput ?? user?.name ?? ''}
                onChange={(e) => setName(e.target.value)}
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
              name="email"
              autoComplete="email"
              required
              value={email}
              maxLength={254}
              onChange={(e) => setEmail(e.target.value)}
            />
          </label>
          {!recovering && (
            <label className="block text-sm font-bold">
              Nomor WhatsApp <span className="font-normal text-[#526c66]">(opsional)</span>
              <input className={field} type="tel" name="phone" autoComplete="tel" maxLength={30} />
            </label>
          )}
          <RequestError error={recovering ? request.error : registration.error} />
          <button className={primary} disabled={busy}>
            {busy
              ? 'Memproses…'
              : recovering
                ? 'Kirim tautan pemulihan'
                : 'Daftar dan dapatkan tiket'}
          </button>
        </form>
      ) : (
        <p className="text-sm text-[#526c66]">
          {state === 'Segera dibuka'
            ? 'Pendaftaran dibuka pada ' + opensAt + '.'
            : 'Pendaftaran untuk acara ini sudah ditutup.'}
        </p>
      )}
      <button
        type="button"
        className={secondary}
        disabled={busy}
        onClick={() => {
          setMode(recovering ? 'register' : 'request')
          request.reset()
          registration.reset()
        }}
      >
        {recovering ? 'Kembali ke acara' : 'Sudah mendaftar? Pulihkan tiket'}
      </button>
    </>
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
  if (preview.data) return <TicketView ticket={{ event, code, qr: preview.data.qr }} />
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
