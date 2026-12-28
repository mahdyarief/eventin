import { useMutation } from '@tanstack/react-query'
import { useCallback, useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'

import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { OfflineManifest } from '@/lib/api/models/offline-manifest'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import {
  loadOfflineManifest,
  markTicketCheckedIn,
  saveOfflineManifest,
  validateOfflineCode,
  type OfflineValidation,
} from '@/lib/offline-manifest'

/** The cached offline manifest of one event for one signed-in scanner. */
export function useOfflineManifest(eventId: string, userId?: string) {
  const scopeUserId = userId?.trim() || undefined
  const [manifest, setManifest] = useState<OfflineManifest | null>(null)
  const manifestRef = useRef<OfflineManifest | null>(null)

  const replace = useCallback((next: OfflineManifest | null) => {
    manifestRef.current = next
    setManifest(next)
  }, [])

  useEffect(() => {
    replace(null)
    if (!scopeUserId) return
    let cancelled = false
    void loadOfflineManifest(eventId, scopeUserId).then((cached) => {
      if (!cancelled) replace(cached)
    })
    return () => {
      cancelled = true
    }
  }, [eventId, scopeUserId, replace])

  const download = useMutation({
    ...adminEventQueries.downloadOfflineManifest(eventId),
    onSuccess: async (next) => {
      if (!scopeUserId) return
      try {
        await saveOfflineManifest(eventId, scopeUserId, next)
      } catch {
        toast.error('Data offline gagal disimpan di perangkat ini.')
        return
      }
      replace(next)
      toast.success(`${next.tickets.length} tiket siap divalidasi saat offline.`)
    },
    onError: (error) => toast.error(axiosErrorMessage(error)),
  })

  /** Null when no manifest is cached: the scan then queues unchecked, as before. */
  const validate = useCallback(async (code: string): Promise<OfflineValidation | null> => {
    const current = manifestRef.current
    if (!current) return null
    return validateOfflineCode(current, code)
  }, [])

  const markCheckedIn = useCallback(
    (validation: OfflineValidation) => {
      const current = manifestRef.current
      if (!current || !validation.ticket || !scopeUserId) return
      const next = markTicketCheckedIn(current, validation.ticket)
      replace(next)
      void saveOfflineManifest(eventId, scopeUserId, next).catch(() => undefined)
    },
    [eventId, scopeUserId, replace],
  )

  return {
    ticketCount: manifest?.tickets.length ?? null,
    generatedAt: manifest?.generated_at ?? null,
    isDownloading: download.isPending,
    download: () => download.mutate(),
    validate,
    markCheckedIn,
  }
}
