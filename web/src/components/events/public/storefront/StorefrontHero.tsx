import { IconArrowDown, IconArrowRight } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'

import { eventTime } from '@/components/events/public/event-time'
import { Button } from '@/components/ui/button'
import { contactLink } from '@/lib/contact-link'
import type { StorefrontItem } from '@/lib/storefront'

export function StorefrontHero({
  name,
  description,
  contact,
  nextOpen,
  note,
}: {
  name?: string
  description?: string
  contact?: string
  nextOpen?: StorefrontItem
  note?: string
}) {
  const contactURL = contact && contactLink(contact)
  const linkClass =
    'rounded-sm text-sm font-bold underline underline-offset-4 focus-visible:ring-[3px] focus-visible:ring-gold focus-visible:outline-none'
  return (
    <section
      aria-labelledby="hero-heading"
      className="grid overflow-hidden rounded-3xl bg-primary-deep text-primary-foreground md:grid-cols-[minmax(0,1.15fr)_minmax(0,1fr)]"
    >
      <div className="relative isolate flex min-w-0 flex-col justify-end px-6 py-9 sm:p-12">
        <Rosette className="absolute -top-16 -left-16 -z-10 size-56 opacity-[0.06]" />
        <Rosette className="absolute -right-20 -bottom-20 -z-10 size-64 opacity-[0.05]" />
        <span aria-hidden className="mb-6 block h-px w-16 bg-gold" />
        <h1
          id="hero-heading"
          className="text-[clamp(2.1rem,5vw,3.25rem)] leading-[1.06] font-extrabold tracking-[-0.04em] text-balance wrap-anywhere"
        >
          {name || 'Kajian dan kegiatan kami'}
        </h1>
        {description && (
          <p className="mt-4 max-w-md text-base leading-relaxed text-pretty wrap-anywhere whitespace-pre-wrap opacity-90 sm:text-lg">
            {description}
          </p>
        )}
        {note && <p className="mt-4 max-w-md text-sm leading-relaxed">{note}</p>}
        <div className="mt-8 flex flex-wrap items-center gap-x-5 gap-y-3">
          <Button
            asChild
            variant="secondary"
            size="lg"
            radius="full"
            className="h-auto min-h-11 max-w-full py-2 text-start whitespace-normal"
          >
            {nextOpen ? (
              <Link to="/e/$slug" params={{ slug: nextOpen.event.slug }}>
                <span className="min-w-0 wrap-anywhere">Daftar: {nextOpen.event.title}</span>
                <IconArrowRight aria-hidden />
              </Link>
            ) : (
              <a href="#agenda-heading">
                Lihat agenda <IconArrowDown aria-hidden />
              </a>
            )}
          </Button>
          {nextOpen && (
            <time
              dateTime={nextOpen.event.starts_at}
              className="text-sm font-semibold tabular-nums opacity-90"
            >
              {eventTime(nextOpen.event, {
                weekday: 'short',
                day: 'numeric',
                month: 'short',
                hour: '2-digit',
                minute: '2-digit',
              })}
            </time>
          )}
        </div>
        <div className="mt-5 flex flex-wrap gap-x-5 gap-y-2">
          {nextOpen && (
            <a className={linkClass} href="#agenda-heading">
              Ke agenda
            </a>
          )}
          {contact &&
            (contactURL ? (
              <a className={linkClass} href={contactURL}>
                Hubungi panitia
              </a>
            ) : (
              <span className="text-sm font-bold wrap-anywhere">Kontak panitia · {contact}</span>
            ))}
        </div>
      </div>
      <img
        src="/mosque.webp"
        alt=""
        fetchPriority="high"
        className="aspect-[16/10] w-full object-cover object-[68%_center] md:aspect-auto md:h-full md:min-h-80"
      />
    </section>
  )
}

/** Eight-point rosette: two squares rotated 45° inside a circle, hairline stroke only. */
function Rosette({ className }: { className: string }) {
  return (
    <svg
      aria-hidden
      viewBox="0 0 100 100"
      fill="none"
      stroke="currentColor"
      strokeWidth="0.6"
      className={className}
    >
      <circle cx="50" cy="50" r="46" />
      <circle cx="50" cy="50" r="18" />
      <rect x="18" y="18" width="64" height="64" />
      <rect x="18" y="18" width="64" height="64" transform="rotate(45 50 50)" />
    </svg>
  )
}
