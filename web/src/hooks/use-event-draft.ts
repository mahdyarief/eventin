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
 * Autosaves the new-event form to this browser, scoped to one account (and
 * optionally to a server event ID after "Simpan draf & lanjutkan"). Writes
 * are debounced and flushed when the page hides or the editor unmounts.
 */
export function useEventDraft(userId: string, eventId?: string) {
  const key = eventDraftKey(userId, eventId)
  const keyRef = useRef(key)
  keyRef.current = key
  const [stored] = useState(() => {
    const draft = readEventDraft(browserStorage(), key)
    if (!draft) return null
    return { savedAt: new Date(draft.savedAt), snapshot: restoreEventSnapshot(draft.snapshot) }
  })
  const [status, setStatus] = useState<EventDraftStatus>('idle')
  const [savedAt, setSavedAt] = useState<Date>()
  const pending = useRef<EventFormSnapshot>(undefined)
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)

  const writeSnapshot = useCallback((targetKey: string, snapshot: EventFormSnapshot) => {
    try {
      setSavedAt(writeEventDraft(browserStorage(), targetKey, snapshot))
      pending.current = undefined
      setStatus('saved')
    } catch {
      // Keep the pending snapshot so "Coba lagi" can write it.
      pending.current = snapshot
      setStatus('error')
    }
  }, [])

  const flush = useCallback(() => {
    clearTimeout(timer.current)
    if (!pending.current) return
    writeSnapshot(keyRef.current, pending.current)
  }, [writeSnapshot])

  const flushTo = useCallback(
    (targetEventId: string, snapshot: EventFormSnapshot) => {
      clearTimeout(timer.current)
      writeSnapshot(eventDraftKey(userId, targetEventId), snapshot)
    },
    [userId, writeSnapshot],
  )

  const schedule = useCallback(
    (snapshot: EventFormSnapshot) => {
      pending.current = snapshot
      setStatus('saving')
      clearTimeout(timer.current)
      timer.current = setTimeout(flush, DEBOUNCE_MS)
    },
    [flush],
  )

  /** Drops pending writes and the stored draft for the active key or a specific event ID. */
  const clear = useCallback(
    (targetEventId?: string) => {
      const targetKey =
        targetEventId === undefined ? keyRef.current : eventDraftKey(userId, targetEventId)
      clearEventDraft(browserStorage(), targetKey)
      if (targetKey !== keyRef.current) return
      clearTimeout(timer.current)
      pending.current = undefined
      setStatus('idle')
      setSavedAt(undefined)
    },
    [userId],
  )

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

  return { stored, status, savedAt, schedule, retry: flush, flushTo, clear }
}
