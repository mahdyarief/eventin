import { IconExternalLink, IconStack2 } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'

import type { PublicEvent } from '@/lib/api/queries/public-events'
import { isSafeHttpsUrl, resolveThemeColor } from '@/lib/event-customization'

export function EventExtraLinks({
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
      <h2 className="text-sm font-bold text-muted-foreground">Informasi tambahan</h2>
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

export function EventSeriesLink({ series }: { series?: PublicEvent['series'] }) {
  if (!series) return null
  return (
    <Link
      to="/s/$slug"
      params={{ slug: series.slug }}
      className="mt-6 inline-flex items-center gap-2 font-semibold text-primary underline-offset-4 hover:underline sm:mx-2"
    >
      <IconStack2 size={18} className="shrink-0" aria-hidden />
      <span className="wrap-anywhere">
        Bagian dari seri {series.title} · pertemuan #{series.position}
      </span>
    </Link>
  )
}
