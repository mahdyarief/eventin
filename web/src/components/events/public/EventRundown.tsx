import { IconClock, IconMapPin, IconMicrophone } from '@tabler/icons-react'

import type { EventSession } from '@/lib/api/models/admin-event'
import { formatGregorianDate, sessionHijriDate, type EventSchedule } from '@/lib/event-date'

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
  event,
}: {
  sessions?: EventSession[]
  event: EventSchedule
}) {
  if (!sessions || sessions.length === 0) return null

  const { timezone } = event
  const uniqueDates = new Set(
    sessions.map((session) => formatGregorianDate(session.starts_at, timezone)),
  )
  const showDate = uniqueDates.size > 1
  const firstHijriDate = sessionHijriDate(sessions[0].starts_at, event)

  return (
    <section aria-labelledby="rundown-heading" className="mt-8 sm:px-2">
      <h2 id="rundown-heading" className="text-xl font-extrabold tracking-tight text-foreground">
        Rundown &amp; sesi
      </h2>
      {!showDate && firstHijriDate && (
        <p className="mt-1 text-sm text-muted-foreground">
          {formatGregorianDate(sessions[0].starts_at, timezone)} · {firstHijriDate}
        </p>
      )}
      <ol className="mt-4 grid gap-3">
        {sessions.map((session, index) => {
          const timeRange = `${formatClock(session.starts_at, timezone)}–${formatClock(session.ends_at, timezone)} ${formatZone(session.starts_at, timezone)}`
          const sessionHijri = showDate ? sessionHijriDate(session.starts_at, event) : ''
          return (
            <li
              key={session.id}
              className="grid grid-cols-[auto_1fr] gap-3 rounded-2xl border border-border bg-card p-4"
            >
              <span
                aria-hidden
                className="flex size-7 items-center justify-center rounded-full bg-accent text-xs font-extrabold text-primary"
              >
                {index + 1}
              </span>
              <div className="min-w-0">
                <p className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-sm font-semibold text-primary">
                  <IconClock size={16} aria-hidden />
                  <span>{timeRange}</span>
                  {showDate && (
                    <span className="font-normal text-muted-foreground">
                      · {formatGregorianDate(session.starts_at, timezone)}
                      {sessionHijri && ` (${sessionHijri})`}
                    </span>
                  )}
                </p>
                <h3 className="mt-1 text-base font-bold text-foreground wrap-anywhere">
                  {session.title}
                </h3>
                {(session.speaker || session.location) && (
                  <div className="mt-1.5 flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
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
