import { IconArrowRight } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'

import { Button } from '@/components/ui/button'
import { contactLink } from '@/lib/contact-link'
import type { StorefrontItem } from '@/lib/storefront'

export function StorefrontHero({
  name,
  description,
  contact,
  nextOpen,
}: {
  name?: string
  description?: string
  contact?: string
  nextOpen?: StorefrontItem
}) {
  const contactURL = contact && contactLink(contact)
  return (
    <section
      aria-labelledby="hero-heading"
      className="relative isolate flex min-h-72 flex-col justify-end overflow-hidden rounded-3xl bg-primary px-6 py-8 text-primary-foreground sm:min-h-80 sm:p-12"
    >
      <img
        src="/mosque.webp"
        alt=""
        fetchPriority="high"
        className="absolute inset-0 -z-20 size-full object-cover object-[68%_center]"
      />
      <div className="absolute inset-0 -z-10 bg-linear-to-r from-primary via-primary/70 to-primary/10" />
      <h1
        id="hero-heading"
        className="max-w-xl text-[clamp(2.3rem,5vw,3.6rem)] leading-[1.04] font-extrabold tracking-[-0.045em] text-balance wrap-anywhere"
      >
        {name || 'Kajian dan kegiatan kami'}
      </h1>
      {description && (
        <p className="mt-4 max-w-md text-base font-medium text-pretty wrap-anywhere whitespace-pre-wrap sm:text-lg">
          {description}
        </p>
      )}
      {!nextOpen && (
        <p className="mt-4 max-w-md text-sm">Jadwal pendaftaran berikutnya segera tampil.</p>
      )}
      <div className="mt-6 flex flex-wrap items-center gap-x-6 gap-y-3">
        <Button asChild variant="secondary" size="lg" radius="full" className="min-h-11">
          {nextOpen ? (
            <Link to="/e/$slug" params={{ slug: nextOpen.event.slug }}>
              <span className="max-w-[60vw] truncate">Daftar: {nextOpen.event.title}</span>
              <IconArrowRight aria-hidden />
            </Link>
          ) : (
            <a href="#agenda-heading">
              Lihat agenda <IconArrowRight aria-hidden />
            </a>
          )}
        </Button>
        {contact &&
          (contactURL ? (
            <a className="text-sm font-bold underline underline-offset-4" href={contactURL}>
              Hubungi panitia
            </a>
          ) : (
            <span className="text-sm font-bold wrap-anywhere">Kontak panitia · {contact}</span>
          ))}
      </div>
    </section>
  )
}
