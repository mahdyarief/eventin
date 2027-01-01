import { formatPercent } from '@/components/events/admin/event-metrics'
import { cn } from '@/lib/utils'

interface ReportStatProps {
  label: string
  value: string
  note: string
  tone?: 'text-success' | 'text-warning'
}

export function ReportStat({ label, value, note, tone }: ReportStatProps) {
  return (
    <div>
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className={cn('mt-1 text-2xl font-semibold tabular-nums', tone)}>{value}</dd>
      <dd className="mt-0.5 text-xs text-muted-foreground tabular-nums">{note}</dd>
    </div>
  )
}

interface SharePart {
  label: string
  rate: number
  className: string
}

/** Two-part share of a total. The legend carries the numbers; the bar is decoration. */
export function ReportShareBar({
  title,
  note,
  parts,
}: {
  title: string
  note: string
  parts: SharePart[]
}) {
  return (
    <section className="border-t pt-5">
      <div className="mb-2 flex flex-wrap items-center justify-between gap-2 text-xs">
        <h3 className="text-sm font-semibold">{title}</h3>
        <ul className="flex flex-wrap gap-x-4 gap-y-1 text-muted-foreground tabular-nums">
          {parts.map((part) => (
            <li key={part.label} className="flex items-center gap-1.5">
              <span aria-hidden className={cn('size-2.5 rounded-full', part.className)} />
              {part.label} {formatPercent(part.rate)}
            </li>
          ))}
        </ul>
      </div>
      <div aria-hidden className="flex h-3 gap-0.5 overflow-hidden rounded-full bg-muted">
        {parts
          .filter((part) => part.rate > 0)
          .map((part) => (
            <div key={part.label} className={part.className} style={{ width: `${part.rate}%` }} />
          ))}
      </div>
      <p className="mt-2 text-xs text-muted-foreground">{note}</p>
    </section>
  )
}
