import { useState } from 'react'

import SimpleAlertDialog from '@/components/block/common/simple-alert-dialog'
import { Button } from '@/components/ui/button'
import type { EventDraftStatus as Status } from '@/hooks/use-event-draft'
import { formatDraftTime } from '@/lib/event-draft-storage'

interface EventDraftStatusProps {
  status: Status
  savedAt?: Date
  /** The event already exists on the server. */
  serverSaved: boolean
  /** True when the user edited the form after the last server save. */
  dirty?: boolean
  onRetry: () => void
  onDiscard: () => void
}

function statusText(status: Status, savedAt?: Date) {
  if (status === 'saving') return 'Menyimpan draf…'
  if (status === 'error') return 'Gagal menyimpan draf di browser ini.'
  if (savedAt) return `Draf tersimpan pukul ${formatDraftTime(savedAt)}`
  return 'Perubahan disimpan otomatis.'
}

function dirtyStatusText(status: Status, savedAt?: Date) {
  if (status === 'saving') return 'Menyimpan salinan lokal…'
  if (status === 'error') return 'Gagal menyimpan salinan lokal di browser ini.'
  if (savedAt) return `Salinan lokal tersimpan pukul ${formatDraftTime(savedAt)}`
  return 'Simpan kembali agar perubahan masuk ke server.'
}

export function EventDraftStatus({
  status,
  savedAt,
  serverSaved,
  dirty = false,
  onRetry,
  onDiscard,
}: EventDraftStatusProps) {
  const [confirming, setConfirming] = useState(false)

  if (serverSaved && dirty) {
    return (
      <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1.5">
        <p
          role="status"
          aria-live="polite"
          className={
            status === 'error'
              ? 'text-sm text-destructive'
              : 'text-sm text-amber-700 dark:text-amber-300'
          }
        >
          <span className="font-medium">Ada perubahan belum disimpan</span> ·{' '}
          {dirtyStatusText(status, savedAt)}
        </p>
        {status === 'error' && (
          <Button type="button" variant="outline" size="sm" onClick={onRetry}>
            Coba lagi
          </Button>
        )}
      </div>
    )
  }

  if (serverSaved) {
    return (
      <p role="status" className="text-sm text-muted-foreground">
        Draf tersimpan di server. Unggah poster, lalu simpan untuk membuka acara.
      </p>
    )
  }

  return (
    <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1.5">
      <p
        aria-live="polite"
        className={
          status === 'error' ? 'text-sm text-destructive' : 'text-sm text-muted-foreground'
        }
      >
        <span className="font-medium">Di perangkat ini</span> · {statusText(status, savedAt)}
      </p>
      {status === 'error' && (
        <Button type="button" variant="outline" size="sm" onClick={onRetry}>
          Coba lagi
        </Button>
      )}
      {(savedAt || status !== 'idle') && (
        <Button
          type="button"
          variant="ghost"
          size="sm"
          className="text-destructive hover:text-destructive"
          onClick={() => setConfirming(true)}
        >
          Buang draf
        </Button>
      )}
      <SimpleAlertDialog
        open={confirming}
        onOpenChange={setConfirming}
        title="Buang draf acara?"
        description="Isian yang tersimpan di perangkat ini akan dihapus dan formulir dikosongkan. Tindakan ini tidak dapat dibatalkan."
        cancelText="Batal"
        confirmText="Buang draf"
        onConfirm={onDiscard}
      />
    </div>
  )
}
