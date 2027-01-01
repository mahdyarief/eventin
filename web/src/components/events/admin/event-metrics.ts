export const MIN_CONVERSION_VIEWS = 5

/** Hide conversion metrics when visits are too low or registrants exceed visits. */
export function shouldShowConversion(pageViews?: number, registered?: number): boolean {
  const views = pageViews ?? 0
  const regs = registered ?? 0
  if (views < MIN_CONVERSION_VIEWS) return false
  if (regs > views) return false
  return true
}

export function formatConversionRate(
  pageViews?: number,
  registered?: number,
  conversionRate?: number,
): string {
  if (!shouldShowConversion(pageViews, registered)) return '—'
  const rate = conversionRate ?? 0
  if (rate > 100) return '—'
  return `${rate.toLocaleString('id-ID', { maximumFractionDigits: 1 })}%`
}

export function formatPercent(value: number) {
  return `${value.toLocaleString('id-ID', { minimumFractionDigits: 0, maximumFractionDigits: 1 })}%`
}
