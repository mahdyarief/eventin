import { useQueryClient } from '@tanstack/react-query'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { toast } from 'sonner'

import { axiosErrorMessage } from '@/lib/api/axios-error'
import { adminEvents } from '@/lib/api/services/admin-events'
import {
  clearByStatuses,
  enqueueScan,
  loadQueue,
  removeScanItem,
  requeueScanForRetry,
  summarizeQueue,
  syncPendingScans,
  type EnqueueScanInput,
  type OfflineScanItem,
} from '@/lib/offline-checkin-queue'
import { useOnlineStatus } from './use-online-status'

export function useOfflineCheckInQueue(eventId: string) {
  const isOnline = useOnlineStatus()
  const queryClient = useQueryClient()
  const [items, setItems] = useState<OfflineScanItem[]>(() => loadQueue(eventId))
  const [isSyncing, setIsSyncing] = useState(false)
  const syncingRef = useRef(false)
  const prevOnlineRef = useRef(isOnline)

  useEffect(() => {
    setItems(loadQueue(eventId))
  }, [eventId])

  const summary = useMemo(() => summarizeQueue(items), [items])

  const syncNow = useCallback(async () => {
    if (syncingRef.current) return
    const pendingCount = loadQueue(eventId).filter((item) => item.status === 'pending').length
    if (pendingCount === 0) return

    syncingRef.current = true
    setIsSyncing(true)
    try {
      const result = await syncPendingScans(
        eventId,
        async (item) => {
          const { data } = await adminEvents.checkIn(eventId, {
            requestId: item.id,
            credential: item.credential,
            gate: item.gate,
          })
          if (!data.data) throw new Error(data.message ?? 'Tiket tidak dapat diverifikasi.')
          return data.data
        },
        {
          formatError: axiosErrorMessage,
          onUpdate: (nextItems) => setItems(nextItems),
        },
      )
      setItems(result.items)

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
  }, [eventId, queryClient])

  useEffect(() => {
    const cameBackOnline = !prevOnlineRef.current && isOnline
    prevOnlineRef.current = isOnline
    if (cameBackOnline && summary.pending > 0) {
      void syncNow()
    }
  }, [isOnline, summary.pending, syncNow])

  useEffect(() => {
    if (isOnline && summary.pending > 0 && !syncingRef.current) {
      void syncNow()
    }
    // Run only when switching event while online to flush leftover queue from previous session.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [eventId])

  const enqueue = useCallback(
    (input: EnqueueScanInput) => {
      const result = enqueueScan(eventId, input)
      setItems(result.items)
      return result
    },
    [eventId],
  )

  const retryItem = useCallback(
    (id: string) => {
      setItems(requeueScanForRetry(eventId, id))
      if (isOnline) void syncNow()
    },
    [eventId, isOnline, syncNow],
  )

  const dismissItem = useCallback(
    (id: string) => {
      setItems(removeScanItem(eventId, id))
    },
    [eventId],
  )

  const clearSynced = useCallback(() => {
    setItems(clearByStatuses(eventId, ['synced']))
  }, [eventId])

  const clearConflicts = useCallback(() => {
    setItems(clearByStatuses(eventId, ['conflict']))
  }, [eventId])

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
