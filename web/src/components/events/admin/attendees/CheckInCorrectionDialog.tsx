import { useState } from 'react'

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
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { CheckInCorrectionAction } from '@/lib/api/models/admin-event'
import type { Attendee } from '@/lib/api/models/attendee'

interface CheckInCorrectionDialogProps {
  attendee?: Attendee
  pending: boolean
  onClose: () => void
  onSubmit: (payload: { action: CheckInCorrectionAction; gate: string; reason: string }) => void
}

export function CheckInCorrectionDialog({
  attendee,
  pending,
  onClose,
  onSubmit,
}: CheckInCorrectionDialogProps) {
  const defaultAction: CheckInCorrectionAction =
    attendee?.status === 'checked_out' ? 'undo' : 'check_out'
  const [action, setAction] = useState<CheckInCorrectionAction>(defaultAction)
  const [gate, setGate] = useState(attendee?.gate ?? '')
  const [reason, setReason] = useState('')
  const [error, setError] = useState('')

  const needsReason = action === 'undo' || action === 'correction'

  function handleConfirm(event: React.MouseEvent<HTMLButtonElement>) {
    event.preventDefault()
    const trimmedReason = reason.trim()
    if (needsReason && !trimmedReason) {
      setError('Alasan wajib diisi untuk undo atau koreksi kehadiran.')
      return
    }
    setError('')
    onSubmit({ action, gate: gate.trim(), reason: trimmedReason })
  }

  return (
    <AlertDialog
      open={Boolean(attendee)}
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Koreksi / Check-out Kehadiran</AlertDialogTitle>
          <AlertDialogDescription>
            Peserta: <strong>{attendee?.name}</strong>. Semua perubahan dicatat dalam log audit
            beserta petugas dan waktu.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <div className="grid gap-3 py-2 text-sm">
          <label className="grid gap-1 font-medium">
            Tindakan
            <Select
              value={action}
              onValueChange={(value) => {
                setAction(value as CheckInCorrectionAction)
                setError('')
              }}
              disabled={pending}
            >
              <SelectTrigger className="font-normal">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {attendee?.status === 'checked_in' && (
                  <SelectItem value="check_out">Catat check-out</SelectItem>
                )}
                <SelectItem value="undo">Undo check-in (batalkan kehadiran)</SelectItem>
                <SelectItem value="correction">Koreksi data check-in (gerbang / status)</SelectItem>
              </SelectContent>
            </Select>
          </label>
          {action !== 'undo' && (
            <label className="grid gap-1 font-medium">
              Gerbang (opsional)
              <Input
                value={gate}
                onChange={(e) => setGate(e.target.value)}
                placeholder="Nama gerbang"
                disabled={pending}
              />
            </label>
          )}
          <label className="grid gap-1 font-medium">
            Alasan {needsReason ? '(wajib)' : '(opsional)'}
            <Input
              value={reason}
              onChange={(e) => {
                setReason(e.target.value)
                if (error) setError('')
              }}
              placeholder="Contoh: salah pindai tiket atau koreksi gerbang"
              maxLength={500}
              disabled={pending}
            />
          </label>
          {error && (
            <p role="alert" className="text-xs text-destructive">
              {error}
            </p>
          )}
        </div>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={pending}>Batal</AlertDialogCancel>
          <AlertDialogAction
            variant={action === 'undo' ? 'destructive' : 'primary'}
            disabled={pending}
            onClick={handleConfirm}
          >
            {pending ? 'Menyimpan…' : 'Simpan'}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
