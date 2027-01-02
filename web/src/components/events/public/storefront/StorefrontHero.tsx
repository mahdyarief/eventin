import type { ReactNode } from 'react'

import { contactLink } from '@/lib/contact-link'
import { DEFAULT_HERO } from '@/lib/hero-image'
import { cn } from '@/lib/utils'

// Longer organizer names step down one size so the next event stays near the first screen.
const LONG_TITLE = 32

/** Organizer identity. `children` is the panel joined to the bottom edge. */
export function StorefrontHero({
  name,
  description,
  contact,
  image,
  children,
}: {
  name?: string
  description?: string
  contact?: string
  /** Empty for a site without a picture. */
  image: string
  children?: ReactNode
}) {
  const title = name || 'Kajian dan kegiatan kami'
  const titleSize = title.length > LONG_TITLE ? 'text-section' : 'text-display'
  const contactURL = contact && contactLink(contact)
  const linkClass =
    'inline-flex min-h-11 items-center rounded-sm text-sm font-bold underline decoration-gold underline-offset-8 hover:decoration-2 focus-visible:ring-[3px] focus-visible:ring-gold focus-visible:outline-none'
  return (
    <section aria-labelledby="hero-heading" className="overflow-hidden rounded-3xl border">
      <div
        className={cn(
          'grid bg-primary-deep text-primary-foreground',
          image && 'md:grid-cols-[minmax(0,1.2fr)_minmax(0,1fr)]',
        )}
      >
        <div className="relative isolate flex min-w-0 flex-col justify-end overflow-hidden px-5 pt-10 pb-6 sm:px-12 sm:pt-20 sm:pb-10">
          <Rosette className="absolute -top-32 -right-32 -z-10 size-72 opacity-[0.07]" />
          <h1 id="hero-heading" className={'text-balance wrap-anywhere ' + titleSize}>
            {title}
          </h1>
          {description && (
            <p className="mt-5 max-w-[46ch] text-base leading-relaxed text-pretty wrap-anywhere whitespace-pre-wrap opacity-90 sm:text-lg">
              {description}
            </p>
          )}
          <div className="mt-6 flex flex-wrap gap-x-6">
            <a className={linkClass} href="#agenda-heading">
              Ke agenda
            </a>
            {contactURL && (
              <a className={linkClass} href={contactURL}>
                Hubungi panitia
              </a>
            )}
            {contact && !contactURL && (
              <span className="inline-flex min-h-11 items-center text-sm font-bold wrap-anywhere">
                Kontak panitia · {contact}
              </span>
            )}
          </div>
        </div>
        {image && (
          // The frame sets the height: uploads may be portrait and are cropped to it.
          <div className="relative order-first aspect-[2/1] md:order-none md:aspect-auto md:min-h-[27rem]">
            <img
              src={image}
              alt=""
              fetchPriority="high"
              className={cn(
                'absolute inset-0 size-full object-cover',
                image === DEFAULT_HERO && 'object-[68%_60%]',
              )}
            />
          </div>
        )}
      </div>
      {children}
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
