import type { ReactNode } from 'react'

import { PublicShell } from '@/components/events/public/public-shell'
import { StorefrontFooter } from '@/components/events/public/storefront/StorefrontFooter'
import { useOrganizer } from '@/lib/api/queries/organizer'

export type LegalSection = { heading: string; body: ReactNode }

/** Shared layout of the public legal pages (/privasi, /ketentuan). */
export function LegalPage({
  title,
  intro,
  updated,
  sections,
}: {
  title: string
  intro: string
  updated: string
  sections: LegalSection[]
}) {
  const organizer = useOrganizer()
  return (
    <PublicShell detail>
      <title>{title + ' · ' + organizer.app_name}</title>
      <header className="rounded-3xl bg-primary-deep px-6 py-9 text-primary-foreground sm:p-12">
        <span aria-hidden className="mb-6 block h-px w-16 bg-gold" />
        <h1 className="text-[clamp(2rem,5vw,3rem)] leading-tight font-extrabold tracking-[-0.04em] text-balance">
          {title}
        </h1>
        <p className="mt-4 max-w-2xl text-base leading-relaxed text-pretty opacity-90 sm:text-lg">
          {intro}
        </p>
        <p className="mt-6 text-sm opacity-80">Terakhir diperbarui {updated}</p>
      </header>
      <article className="mx-auto mt-10 max-w-prose space-y-9 leading-relaxed text-pretty">
        {sections.map((section, index) => (
          <section key={section.heading} aria-labelledby={'legal-' + index}>
            <h2 id={'legal-' + index} className="text-xl font-extrabold tracking-tight">
              {index + 1}. {section.heading}
            </h2>
            <div className="mt-3 space-y-3 text-muted-foreground [&_li]:ml-5 [&_li]:list-disc [&_ul]:space-y-1.5">
              {section.body}
            </div>
          </section>
        ))}
      </article>
      <StorefrontFooter name={organizer.name} contact={organizer.contact} />
    </PublicShell>
  )
}
