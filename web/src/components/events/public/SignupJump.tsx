import { ArrowDown } from 'lucide-react'
import type { RefObject } from 'react'

import type { PublicEvent } from '@/lib/api/queries/public-events'
import { resolveCtaText, resolveThemeColor } from '@/lib/event-customization'

import { registrationState } from './event-time'
import { PublicAction } from './public-action'

function jumpLabel(event: PublicEvent) {
  const state = registrationState(event)
  if (state === 'Terbuka') return resolveCtaText(event.cta_text)
  // The waiting list form cannot send the invite code that a private event requires.
  if (state === 'Kuota penuh' && !event.is_private) return 'Masuk daftar tunggu'
  return ''
}

function moveTo(panel: HTMLElement | null) {
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  panel?.focus({ preventScroll: true })
  panel?.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth', block: 'start' })
}

/**
 * Below `lg` the ticket panel sits under the whole event, so this leads to it from the title.
 * A button, not an anchor: the URL hash carries ticket tokens and remounts the panel.
 */
export function SignupJump({
  event,
  panel,
}: {
  event: PublicEvent
  panel: RefObject<HTMLElement | null>
}) {
  const label = jumpLabel(event)
  if (!label) return null
  return (
    <PublicAction
      type="button"
      // Shown only while the panel holds a sign-up form, not a ticket, a claim or a recovery.
      className="mt-4 hidden py-2 wrap-anywhere whitespace-normal max-lg:group-has-data-signup-form/event:flex"
      style={{ backgroundColor: resolveThemeColor(event.theme_color) }}
      onClick={() => moveTo(panel.current)}
    >
      {label}
      <ArrowDown aria-hidden />
    </PublicAction>
  )
}
