import {
  IconArrowUpRight,
  IconCalendarEvent,
  IconClock,
  IconMapPin,
  IconSearch,
} from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { useState } from 'react'

import { eventTime, registrationState } from '@/components/events/public/event-time'
import { LoadState, PublicShell } from '@/components/events/public/public-shell'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'
import { formatHijriDate } from '@/lib/hijri-date'

function contactLink(contact: string) {
  if (/^https:\/\//i.test(contact)) return contact
  if (/^[^\s@]+@[^\s@]+$/.test(contact)) return 'mailto:' + contact
  if (/^\+?[\d\s()-]+$/.test(contact)) return 'tel:' + contact.replace(/[^\d+]/g, '')
}

export function Agenda() {
  const profile = useOrganizer()
  const organizer = profile.name
  const contact = profile.contact
  const contactURL = contact && contactLink(contact)
  const events = useQuery(publicEventQueries.list)
  const [search, setSearch] = useState('')
  const query = search.trim().toLowerCase()
  const matches = events.data?.filter(({ title, speaker, location }) =>
    [title, speaker, location].some((field) => field?.toLowerCase().includes(query)),
  )

  function renderAgenda() {
    if (!events.data)
      return <LoadState pending={events.isPending} retry={() => void events.refetch()} />
    if (matches?.length)
      return (
        <ul className="divide-y divide-[#dce4df] border-y border-[#dce4df]">
          {matches.map((event) => (
            <li key={event.id}>
              <AgendaItem event={event} />
            </li>
          ))}
        </ul>
      )
    return (
      <div
        role="status"
        className="flex flex-col items-center gap-3 rounded-2xl border border-dashed border-[#cddbd4] py-12 text-center"
      >
        <IconCalendarEvent size={36} stroke={1.5} className="text-[#477d70]" aria-hidden />
        <p className="text-lg font-bold">
          {query ? 'Acara tidak ditemukan' : 'Belum ada acara terbit'}
        </p>
        {query ? (
          <button
            type="button"
            onClick={() => setSearch('')}
            className="cursor-pointer text-sm font-bold text-[#086451] underline"
          >
            Hapus pencarian
          </button>
        ) : (
          <p className="text-sm text-[#526c66]">Jadwal berikutnya akan tampil di sini.</p>
        )}
      </div>
    )
  }
  return (
    <PublicShell>
      <title>{'Agenda acara · ' + (organizer || profile.app_name)}</title>
      <section className="relative isolate flex min-h-72 flex-col justify-end overflow-hidden rounded-3xl bg-[#073b36] px-6 py-8 text-white sm:min-h-80 sm:p-12">
        <img
          src="/mosque.webp"
          alt=""
          fetchPriority="high"
          className="absolute inset-0 -z-20 size-full object-cover object-[68%_center]"
        />
        <div className="absolute inset-0 -z-10 bg-linear-to-r from-[#062f2c]/95 via-[#062f2c]/60 to-[#062f2c]/10" />
        <h1 className="max-w-xl text-[clamp(2.3rem,5vw,3.6rem)] leading-[1.04] font-extrabold tracking-[-0.045em] text-balance wrap-anywhere">
          {organizer || 'Kajian dan kegiatan kami'}
        </h1>
        {profile.description && (
          <p className="mt-4 max-w-md text-base font-medium text-pretty wrap-anywhere whitespace-pre-wrap text-white/95 sm:text-lg">
            {profile.description}
          </p>
        )}
        {contact && (
          <div className="mt-4 text-sm font-bold wrap-anywhere">
            {contactURL ? (
              <a className="underline underline-offset-4" href={contactURL}>
                Hubungi panitia
              </a>
            ) : (
              <>Kontak panitia · {contact}</>
            )}
          </div>
        )}
      </section>
      <div className="mt-9 mb-5 flex flex-wrap items-center justify-between gap-4 sm:mt-12">
        <h2 className="text-2xl font-extrabold tracking-tight sm:text-3xl">Agenda acara</h2>
        {Boolean(events.data?.length) && (
          <label className="flex w-full items-center gap-2 rounded-xl border border-[#d2ddd7] bg-white px-4 py-3 text-[#526c66] focus-within:ring-2 focus-within:ring-[#08705c] sm:w-80">
            <IconSearch size={20} aria-hidden />
            <input
              type="search"
              aria-label="Cari acara, pemateri, atau lokasi"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="min-w-0 grow text-base outline-none placeholder:text-[#667b75] sm:text-sm"
              placeholder="Cari acara, pemateri, atau lokasi"
            />
          </label>
        )}
      </div>
      {renderAgenda()}
    </PublicShell>
  )
}

function AgendaItem({ event }: { event: PublicEvent }) {
  const status = registrationState(event)
  const hijriDate = formatHijriDate(event.starts_at, event.timezone)
  return (
    <Link
      to="/e/$slug"
      params={{ slug: event.slug }}
      className="group flex items-start gap-4 py-6 sm:items-center sm:gap-7"
    >
      <time
        dateTime={event.starts_at}
        className="flex w-15 shrink-0 flex-col items-center rounded-2xl bg-[#e5f1ea] py-3 text-[#075849] sm:w-20"
      >
        <span className="text-2xl leading-tight font-extrabold sm:text-3xl">
          {eventTime(event, { day: '2-digit' })}
        </span>
        <span className="text-xs font-extrabold tracking-wider uppercase">
          {eventTime(event, { month: 'short' })}
        </span>
      </time>
      {event.banner_url && (
        <img
          src={event.banner_url}
          alt=""
          className="hidden h-18 w-28 shrink-0 rounded-xl border border-[#dce4df] object-cover md:block"
        />
      )}
      <div className="min-w-0 grow">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h3 className="text-lg leading-tight font-extrabold tracking-tight wrap-anywhere group-hover:text-[#08705c] sm:text-xl">
            {event.title}
          </h3>
          <span
            className={
              status === 'Terbuka'
                ? 'text-sm font-bold text-[#08705c]'
                : 'text-sm font-bold text-[#78552a]'
            }
          >
            {status}
          </span>
        </div>
        {event.speaker && (
          <p className="mt-1 text-sm font-semibold wrap-anywhere text-[#425951]">{event.speaker}</p>
        )}
        <div className="mt-2 flex flex-wrap gap-x-5 gap-y-1 text-sm text-[#516862]">
          <span className="inline-flex items-center gap-1.5">
            <IconClock size={16} aria-hidden />
            <span>
              {eventTime(event, {
                weekday: 'long',
                year: 'numeric',
                month: 'short',
                day: 'numeric',
                hour: '2-digit',
                minute: '2-digit',
                timeZoneName: 'short',
              })}
              {hijriDate && <span className="text-[#477d70]"> · {hijriDate}</span>}
            </span>
          </span>
          <span className="inline-flex items-center gap-1.5 wrap-anywhere">
            <IconMapPin className="shrink-0" size={16} aria-hidden />
            {event.location}
          </span>
        </div>
      </div>
      <span className="grid size-8 shrink-0 place-items-center rounded-full border border-[#d1ded7] transition-colors group-hover:bg-[#086451] group-hover:text-white sm:size-11">
        <IconArrowUpRight size={20} aria-hidden />
      </span>
    </Link>
  )
}
