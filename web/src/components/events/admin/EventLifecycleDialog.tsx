import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

export type LifecycleAction = 'cancel' | 'archive' | 'delete'

interface EventLifecycleDialogProps {
  event: ManagedEvent
  action: LifecycleAction
  onClose: () => void
}

const dialogCopy: Record<
  LifecycleAction,
  { title: string; confirmLabel: string; success: string; destructive: boolean }
> = {
  cancel: {
    title: 'Batalkan acara?',
    confirmLabel: 'Batalkan acara',
    success: 'Acara dibatalkan',
    destructive: true,
  },
  archive: {
    title: 'Arsipkan acara?',
    confirmLabel: 'Arsipkan',
    success: 'Acara diarsipkan',
    destructive: false,
  },
  delete: {
    title: 'Hapus draf acara?',
    confirmLabel: 'Hapus draf',
    success: 'Draf acara dihapus',
    destructive: true,
  },
}

function descriptionFor(action: LifecycleAction, event: ManagedEvent) {
  switch (action) {
    case 'cancel':
      return `Pendaftaran dan check-in untuk "${event.title}" akan dihentikan. Riwayat peserta tetap terjaga dan halaman acara akan menampilkan pemberitahuan pembatalan.`
    case 'archive':
      return `"${event.title}" akan disembunyikan dari agenda publik. Riwayat peserta tetap tersimpan dan masih dapat diakses dari dashboard.`
    case 'delete':
      return `Draf kosong "${event.title}" akan dihapus secara permanen. Hanya draf tanpa peserta yang dapat dihapus.`
  }
}

export function EventLifecycleDialog({ event, action, onClose }: EventLifecycleDialogProps) {
  const [reason, setReason] = useState('')
  const cancelMutation = useMutation(adminEventQueries.cancel())
  const archiveMutation = useMutation(adminEventQueries.archive())
  const deleteMutation = useMutation(adminEventQueries.remove())

  const pending = cancelMutation.isPending || archiveMutation.isPending || deleteMutation.isPending
  const error = cancelMutation.error ?? archiveMutation.error ?? deleteMutation.error
  const copy = dialogCopy[action]

  function handleConfirm() {
    const callbacks = {
      onSuccess: () => {
        toast.success(copy.success)
        onClose()
      },
      onError: (err: unknown) => toast.error(axiosErrorMessage(err)),
    }
    if (action === 'cancel') {
      cancelMutation.mutate({ id: event.id, reason: reason.trim() }, callbacks)
      return
    }
    if (action === 'archive') {
      archiveMutation.mutate(event.id, callbacks)
      return
    }
    deleteMutation.mutate(event.id, callbacks)
  }

  return (
    <AlertDialog
      open
      onOpenChange={(open) => {
        if (!open && !pending) onClose()
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{copy.title}</AlertDialogTitle>
          <AlertDialogDescription>{descriptionFor(action, event)}</AlertDialogDescription>
        </AlertDialogHeader>
        {action === 'cancel' && (
          <div className="grid gap-2">
            <Label htmlFor="cancel-reason">Alasan pembatalan (opsional)</Label>
            <Textarea
              id="cancel-reason"
              value={reason}
              maxLength={500}
              rows={3}
              disabled={pending}
              placeholder="Contoh: Acara dijadwalkan ulang karena kondisi cuaca."
              onChange={(e) => setReason(e.target.value)}
            />
          </div>
        )}
        {error && (
          <p role="alert" className="text-sm text-destructive">
            {axiosErrorMessage(error)}
          </p>
        )}
        <AlertDialogFooter>
          <AlertDialogCancel disabled={pending} onClick={onClose}>
            Kembali
          </AlertDialogCancel>
          <AlertDialogAction
            variant={copy.destructive ? 'destructive' : 'primary'}
            className={copy.destructive ? 'text-white' : ''}
            disabled={pending}
            onClick={(e) => {
              e.preventDefault()
              handleConfirm()
            }}
          >
            {pending ? 'Memproses…' : copy.confirmLabel}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
