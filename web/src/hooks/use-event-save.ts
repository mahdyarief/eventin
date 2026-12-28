import { useMutation } from '@tanstack/react-query'
import type { AxiosError } from 'axios'
import { useRef, useState } from 'react'

import type { EventDraft, ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { createScanId } from '@/lib/offline-checkin-queue'

/** A 4xx answer is final for that payload; anything else may have been applied. */
function isDefinitiveRejection(error: unknown) {
  const status = (error as AxiosError | undefined)?.response?.status
  return status !== undefined && status < 500
}

export interface EventSaveMeta {
  /** False when a newer save or replace started after this request began. */
  isLatest: boolean
}

/**
 * Saves an event at most once per click. A synchronous lock blocks double
 * submits before React re-renders, an idempotency key lets the server replay
 * a retried request whose response was lost, and once the first POST returns
 * an ID every later save PATCHes that same event.
 *
 * shortcut: the server keeps idempotency keys in process memory for 30 minutes,
 * so a retry after a restart can still duplicate; needs durable keys to upgrade.
 */
export function useEventSave(event?: ManagedEvent) {
  const save = useMutation(adminEventQueries.save())
  const [created, setCreated] = useState<ManagedEvent>()
  const locked = useRef(false)
  const revision = useRef(0)
  const attempt = useRef<{ payload: string; key: string }>(undefined)
  // An edited event keeps following its query; only a newly created one lives here.
  const current = event ?? created

  function replace(next: ManagedEvent) {
    revision.current += 1
    setCreated(next)
  }

  function submit(body: EventDraft, onSuccess: (saved: ManagedEvent, meta: EventSaveMeta) => void) {
    if (locked.current) return
    locked.current = true
    const id = current?.id
    const payload = JSON.stringify({ id, body })
    if (attempt.current?.payload !== payload) attempt.current = { payload, key: createScanId() }
    const requestRev = ++revision.current
    save.mutate(
      { id, body, idempotencyKey: attempt.current.key },
      {
        onSuccess: (response) => {
          const saved = response.data.data
          const isLatest = requestRev === revision.current
          if (attempt.current?.payload === payload) attempt.current = undefined
          setCreated((prev) => (isLatest || !prev ? saved : prev))
          onSuccess(saved, { isLatest })
        },
        onError: (error) => {
          if (isDefinitiveRejection(error) && requestRev === revision.current) {
            attempt.current = undefined
          }
        },
        onSettled: () => {
          locked.current = false
        },
      },
    )
  }

  return {
    current,
    submit,
    isPending: save.isPending,
    error: save.error,
    /** Keeps the created event current after a banner upload or removal. */
    replace,
  }
}
