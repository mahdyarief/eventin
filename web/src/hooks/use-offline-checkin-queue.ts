import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { toast } from 'sonner'

import { axiosErrorMessage } from '@/lib/api/axios-error'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import {
  clearByStatuses,
  enqueueScan,
  loadQueue,
  prepareOfflineQueueStorage,
  removeScanItem,
  requeueScanForRetry,
  summarizeQueue,
  syncPendingScans,
  type EnqueueScanInput,
  type OfflineScanItem,
} from '@/lib/offline-checkin-queue'
import { useOnlineStatus } from './use-online-status'

const RETRY_BASE_DELAY_MS = 10_000
const RETRY_MAX_DELAY_MS = 60_000

export function useOfflineCheckInQueue(eventId: string, userId?: string) {
  const scopeUserId = userId?.trim() || undefined
  const isOnline = useOnlineStatus()
  const queryClient = useQueryClient()
  const { mutateAsync: submitCheckIn } = useMutation(adminEventQueries.checkIn(eventId))
  const [items, setItems] = useState<OfflineScanItem[]>(() =>
    scopeUserId ? loadQueue(eventId, undefined, scopeUserId) : [],
  )
  const [isSyncing, setIsSyncing] = useState(false)
  const syncingRef = useRef(false)
  const prevOnlineRef = useRef(isOnline)
  const retryAttemptRef = useRef(0)

  useEffect(() => {
    retryAttemptRef.current = 0
    setItems(scopeUserId ? loadQueue(eventId, undefined, scopeUserId) : [])
    if (!scopeUserId) return
    let cancelled = false
    // Reload once IndexedDB is ready and any old localStorage queue has moved there.
    void prepareOfflineQueueStorage().then(() => {
      if (!cancelled) setItems(loadQueue(eventId, undefined, scopeUserId))
    })
    return () => {
      cancelled = true
    }
  }, [eventId, scopeUserId])

  const summary = useMemo(() => summarizeQueue(items), [items])

  const syncNow = useCallback(async () => {
    if (syncingRef.current || !scopeUserId) return
    // Claim the lock before awaiting so a second caller cannot start a parallel sync.
    syncingRef.current = true
    await prepareOfflineQueueStorage()
    const pendingCount = loadQueue(eventId, undefined, scopeUserId).filter(
      (item) => item.status === 'pending',
    ).length
    if (pendingCount === 0) {
      syncingRef.current = false
      return
    }

    setIsSyncing(true)
    try {
      const result = await syncPendingScans(
        eventId,
        (item) => {
          if (!item.credential) {
            return Promise.reject(new Error('Kredensial scan sudah dihapus.'))
          }
          return submitCheckIn({
            requestId: item.id,
            credential: item.credential,
            gate: item.gate,
          })
        },
        {
          userId: scopeUserId,
          formatError: axiosErrorMessage,
          onUpdate: (nextItems) => setItems(nextItems),
        },
      )
      setItems(result.items)

      if (result.deferred > 0) {
        retryAttemptRef.current += 1
      } else {
        retryAttemptRef.current = 0
      }

      if (result.synced > 0 || result.conflict > 0) {
        void queryClient.invalidateQueries({ queryKey: ['manage-events'] })
        void queryClient.invalidateQueries({ queryKey: ['manage-events', 'scan-logs', eventId] })
      }
      if (result.conflict > 0) {
        toast.warning(`${result.conflict} scan offline memiliki konflik dengan data server.`)
        return
      }
      if (result.synced > 0 && result.failed === 0 && result.deferred === 0) {
        toast.success(`${result.synced} scan offline berhasil disinkronkan.`)
      }
    } finally {
      syncingRef.current = false
      setIsSyncing(false)
    }
  }, [eventId, scopeUserId, queryClient, submitCheckIn])

  useEffect(() => {
    const cameBackOnline = !prevOnlineRef.current && isOnline
    prevOnlineRef.current = isOnline
    if (cameBackOnline && scopeUserId && summary.pending > 0) {
      retryAttemptRef.current = 0
      void syncNow()
    }
  }, [isOnline, scopeUserId, summary.pending, syncNow])

  useEffect(() => {
    if (isOnline && scopeUserId && summary.pending > 0 && !syncingRef.current) {
      void syncNow()
    }
    // Run only when switching event/account while online to flush leftover queue from previous session.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [eventId, scopeUserId])

  useEffect(() => {
    if (summary.pending === 0) {
      retryAttemptRef.current = 0
      return
    }
    if (!isOnline || !scopeUserId || isSyncing) return
    const delay = Math.min(RETRY_BASE_DELAY_MS * 2 ** retryAttemptRef.current, RETRY_MAX_DELAY_MS)
    const timer = window.setTimeout(() => {
      if (!syncingRef.current) {
        void syncNow()
      }
    }, delay)
    return () => window.clearTimeout(timer)
  }, [isOnline, scopeUserId, summary.pending, isSyncing, syncNow])

  const enqueue = useCallback(
    (input: EnqueueScanInput) => {
      if (!scopeUserId) {
        return enqueueScan(eventId, input, null)
      }
      const result = enqueueScan(eventId, input, undefined, scopeUserId)
      setItems(result.items)
      return result
    },
    [eventId, scopeUserId],
  )

  const retryItem = useCallback(
    (id: string) => {
      if (!scopeUserId) return
      retryAttemptRef.current = 0
      setItems(requeueScanForRetry(eventId, id, undefined, undefined, scopeUserId))
      if (isOnline) void syncNow()
    },
    [eventId, scopeUserId, isOnline, syncNow],
  )

  const dismissItem = useCallback(
    (id: string) => {
      if (!scopeUserId) return
      setItems(removeScanItem(eventId, id, undefined, scopeUserId))
    },
    [eventId, scopeUserId],
  )

  const clearSynced = useCallback(() => {
    if (!scopeUserId) return
    setItems(clearByStatuses(eventId, ['synced'], undefined, scopeUserId))
  }, [eventId, scopeUserId])

  const clearConflicts = useCallback(() => {
    if (!scopeUserId) return
    setItems(clearByStatuses(eventId, ['conflict'], undefined, scopeUserId))
  }, [eventId, scopeUserId])

  return {
    isOnline,
    isSyncing,
    items,
    summary,
    enqueue,
    syncNow,
    retryItem,
    dismissItem,
    clearSynced,
    clearConflicts,
  }
}
