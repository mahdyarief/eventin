import { useMutation } from '@tanstack/react-query'
import { toast } from 'sonner'

import { openOrDownloadPdf } from '@/components/events/admin/download-blob'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

function slugPart(input: string, fallback: string) {
  const clean = input
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 48)
  return clean || fallback
}

export function useBadgePrint(eventId: string, eventSlug: string) {
  const bulk = useMutation(adminEventQueries.downloadBadges())
  const single = useMutation(adminEventQueries.downloadAttendeeBadge())

  function printAll() {
    bulk.mutate(eventId, {
      onSuccess: (blob) => openOrDownloadPdf(blob, `tanda-nama-${eventSlug}.pdf`),
      onError: (err) => toast.error(axiosErrorMessage(err) || 'Gagal membuat PDF tanda nama.'),
    })
  }

  function printOne(registrationId: string, attendeeName: string) {
    single.mutate(
      { id: eventId, registrationId },
      {
        onSuccess: (blob) =>
          openOrDownloadPdf(
            blob,
            `tanda-nama-${eventSlug}-${slugPart(attendeeName, 'peserta')}.pdf`,
          ),
        onError: (err) =>
          toast.error(axiosErrorMessage(err) || 'Gagal membuat tanda nama peserta.'),
      },
    )
  }

  return {
    printAll,
    printOne,
    printingAll: bulk.isPending,
    printingId: single.isPending ? single.variables?.registrationId : undefined,
  }
}
