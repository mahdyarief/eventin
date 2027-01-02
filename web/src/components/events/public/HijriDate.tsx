/**
 * The Hijri date set apart from the Gregorian one above it. The text is shown exactly as given.
 * `compact` puts the label and the date on one line, in the surrounding text colour.
 */
export function HijriDate({ text, compact = false }: { text: string; compact?: boolean }) {
  if (!text) return null
  if (compact)
    return (
      <span className="mt-1.5 block max-w-60 border-t border-foreground/25 pt-1.5 text-xs wrap-anywhere">
        Hijriah <span className="font-bold">{text}</span>
      </span>
    )
  return (
    <span className="mt-3 block w-full max-w-60 border-t border-foreground/25 pt-2 text-foreground">
      <span className="block text-xs font-normal">Hijriah</span>{' '}
      <span className="block text-sm font-bold text-balance wrap-anywhere">{text}</span>
    </span>
  )
}
