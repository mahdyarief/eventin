import { IconClock, IconMapPin, IconMicrophone } from '@tabler/icons-react'

import type { EventSession } from '@/lib/api/models/admin-event'
import { formatHijriDate } from '@/lib/hijri-date'

function formatDateKey(iso: string, timezone: string): string {
  return new Intl.DateTimeFormat('id-ID', {
    timeZone: timezone,
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(new Date(iso))
}

function formatClock(iso: string, timezone: string): string {
  return new Intl.DateTimeFormat('id-ID', {
    timeZone: timezone,
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(iso))
}

function formatZone(iso: string, timezone: string): string {
  const parts = new Intl.DateTimeFormat('id-ID', {
    timeZone: timezone,
    timeZoneName: 'short',
  }).formatToParts(new Date(iso))
  return parts.find((part) => part.type === 'timeZoneName')?.value ?? timezone
}

export function EventRundown({
  sessions,
  timezone,
}: {
  sessions?: EventSession[]
  timezone: string
}) {
  if (!sessions || sessions.length === 0) return null

  const uniqueDates = new Set(sessions.map((session) => formatDateKey(session.starts_at, timezone)))
  const showDate = uniqueDates.size > 1
  const firstHijriDate = formatHijriDate(sessions[0].starts_at, timezone)

  return (
    <section aria-labelledby="rundown-heading" className="mt-8 sm:px-2">
      <h2 id="rundown-heading" className="text-xl font-extrabold tracking-tight text-[#073b36]">
        Rundown &amp; sesi
      </h2>
      {!showDate && firstHijriDate && (
        <p className="mt-1 text-sm text-[#526c66]">
          {formatDateKey(sessions[0].starts_at, timezone)} · {firstHijriDate}
        </p>
      )}
      <ol className="mt-4 grid gap-3">
        {sessions.map((session, index) => {
          const timeRange = `${formatClock(session.starts_at, timezone)}–${formatClock(session.ends_at, timezone)} ${formatZone(session.starts_at, timezone)}`
          const sessionHijri = showDate ? formatHijriDate(session.starts_at, timezone) : ''
          return (
            <li
              key={session.id}
              className="grid grid-cols-[auto_1fr] gap-3 rounded-2xl border border-[#dbe5df] bg-white p-4"
            >
              <span
                aria-hidden
                className="flex size-7 items-center justify-center rounded-full bg-[#e6f3ef] text-xs font-extrabold text-[#086451]"
              >
                {index + 1}
              </span>
              <div className="min-w-0">
                <p className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-sm font-semibold text-[#086451]">
                  <IconClock size={16} aria-hidden />
                  <span>{timeRange}</span>
                  {showDate && (
                    <span className="font-normal text-[#526c66]">
                      · {formatDateKey(session.starts_at, timezone)}
                      {sessionHijri && ` (${sessionHijri})`}
                    </span>
                  )}
                </p>
                <h3 className="mt-1 text-base font-bold text-[#0f2924] wrap-anywhere">
                  {session.title}
                </h3>
                {(session.speaker || session.location) && (
                  <div className="mt-1.5 flex flex-wrap gap-x-4 gap-y-1 text-sm text-[#526c66]">
                    {session.speaker && (
                      <span className="inline-flex items-center gap-1.5 wrap-anywhere">
                        <IconMicrophone size={15} aria-hidden />
                        {session.speaker}
                      </span>
                    )}
                    {session.location && (
                      <span className="inline-flex items-center gap-1.5 wrap-anywhere">
                        <IconMapPin size={15} aria-hidden />
                        {session.location}
                      </span>
                    )}
                  </div>
                )}
              </div>
            </li>
          )
        })}
      </ol>
    </section>
  )
}
