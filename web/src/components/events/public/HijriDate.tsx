/** The Hijri date set apart from the Gregorian one above it. The text is shown exactly as given. */
export function HijriDate({ text }: { text: string }) {
  if (!text) return null
  return (
    <span className="mt-3 block w-full max-w-60 border-t border-foreground/25 pt-2 text-foreground">
      <span className="block text-xs font-normal">Hijriah</span>{' '}
      <span className="block text-sm font-bold wrap-anywhere">{text}</span>
    </span>
  )
}
