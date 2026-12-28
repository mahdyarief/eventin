import { useCallback, useEffect, useRef, useState } from 'react'

import {
  browserStorage,
  clearEventDraft,
  eventDraftKey,
  readEventDraft,
  writeEventDraft,
} from '@/lib/event-draft-storage'
import { restoreEventSnapshot, type EventFormSnapshot } from '@/lib/event-editor'

export type EventDraftStatus = 'idle' | 'saving' | 'saved' | 'error'

const DEBOUNCE_MS = 500

/**
 * Autosaves the new-event form to this browser, scoped to one account. Writes
 * are debounced and flushed when the page hides or the editor unmounts.
 */
export function useEventDraft(userId: string) {
  const key = eventDraftKey(userId)
  const [stored] = useState(() => {
    const draft = readEventDraft(browserStorage(), key)
    if (!draft) return null
    return { savedAt: new Date(draft.savedAt), snapshot: restoreEventSnapshot(draft.snapshot) }
  })
  const [status, setStatus] = useState<EventDraftStatus>('idle')
  const [savedAt, setSavedAt] = useState<Date>()
  const pending = useRef<EventFormSnapshot>(undefined)
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)

  const flush = useCallback(() => {
    clearTimeout(timer.current)
    if (!pending.current) return
    try {
      setSavedAt(writeEventDraft(browserStorage(), key, pending.current))
      pending.current = undefined
      setStatus('saved')
    } catch {
      // Keep the pending snapshot so "Coba lagi" can write it.
      setStatus('error')
    }
  }, [key])

  const schedule = useCallback(
    (snapshot: EventFormSnapshot) => {
      pending.current = snapshot
      setStatus('saving')
      clearTimeout(timer.current)
      timer.current = setTimeout(flush, DEBOUNCE_MS)
    },
    [flush],
  )

  /** Drops pending writes and the stored draft, e.g. after a server save or "Buang draf". */
  const clear = useCallback(() => {
    clearTimeout(timer.current)
    pending.current = undefined
    clearEventDraft(browserStorage(), key)
    setStatus('idle')
    setSavedAt(undefined)
  }, [key])

  useEffect(() => {
    const onHide = () => {
      if (document.visibilityState === 'hidden') flush()
    }
    window.addEventListener('pagehide', flush)
    document.addEventListener('visibilitychange', onHide)
    return () => {
      window.removeEventListener('pagehide', flush)
      document.removeEventListener('visibilitychange', onHide)
      flush()
    }
  }, [flush])

  return { stored, status, savedAt, schedule, retry: flush, clear }
}
