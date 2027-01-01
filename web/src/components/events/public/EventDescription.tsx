import { useMemo } from 'react'

import { sanitizeRichHtml } from '@/lib/safe-html'

export function EventDescription({ html }: { html?: string }) {
  const safeHtml = useMemo(() => (html ? sanitizeRichHtml(html) : ''), [html])
  if (!safeHtml) return null

  return (
    <section
      aria-label="Deskripsi acara"
      className="mt-6 rounded-2xl border border-border bg-card p-5 text-foreground shadow-[0_4px_20px_#0b342706] sm:p-6"
    >
      <h2 className="mb-3 text-base font-extrabold tracking-tight text-foreground">
        Tentang acara
      </h2>
      <div
        className="space-y-2.5 text-sm leading-relaxed break-words sm:text-[15px] [&_a]:font-semibold [&_a]:text-primary [&_a]:underline [&_a]:underline-offset-2 [&_blockquote]:border-l-2 [&_blockquote]:border-primary/40 [&_blockquote]:pl-3.5 [&_blockquote]:italic [&_blockquote]:text-muted-foreground [&_code]:rounded [&_code]:bg-muted/50 [&_code]:px-1.5 [&_code]:py-0.5 [&_code]:text-[0.9em] [&_h2]:pt-2 [&_h2]:text-lg [&_h2]:font-bold [&_h2]:text-foreground [&_h3]:pt-1.5 [&_h3]:text-base [&_h3]:font-bold [&_h3]:text-foreground [&_ol]:list-decimal [&_ol]:space-y-1 [&_ol]:pl-5 [&_ul]:list-disc [&_ul]:space-y-1 [&_ul]:pl-5"
        dangerouslySetInnerHTML={{ __html: safeHtml }}
      />
    </section>
  )
}
