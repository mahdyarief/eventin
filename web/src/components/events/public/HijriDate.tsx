import { splitHijriDate } from '@/lib/hijri-date'
import { cn } from '@/lib/utils'

/**
 * The Hijri date as its own solid emerald field, next to a Gregorian date.
 * `className` sets the shape: a full-width band in a date tile, a rounded block elsewhere.
 */
export function HijriDate({ text, className }: { text: string; className?: string }) {
  if (!text) return null
  const parts = splitHijriDate(text)
  return (
    <span
      className={cn(
        'flex flex-wrap items-center gap-x-2 bg-primary-deep text-primary-foreground',
        className,
      )}
    >
      {parts ? (
        <>
          <span className="text-2xl leading-none font-extrabold tabular-nums">{parts.day}</span>{' '}
          <span className="text-xs leading-4">
            <span className="block font-bold tracking-wider uppercase">{parts.month}</span>{' '}
            <span className="block font-normal">{parts.year}</span>
          </span>
        </>
      ) : (
        <span className="text-xs leading-relaxed font-semibold wrap-anywhere">{text}</span>
      )}
    </span>
  )
}
