import {
  AlertTriangle,
  CheckCircle2,
  Clock,
  RefreshCw,
  Trash2,
  Wifi,
  WifiOff,
  X,
} from 'lucide-react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import type { OfflineQueueSummary, OfflineScanItem } from '@/lib/offline-checkin-queue'

interface OfflineCheckInPanelProps {
  timezone: string
  isOnline: boolean
  isSyncing: boolean
  items: OfflineScanItem[]
  summary: OfflineQueueSummary
  onSyncNow: () => void
  onRetryItem: (id: string) => void
  onDismissItem: (id: string) => void
  onClearSynced: () => void
  onClearConflicts: () => void
}

function formatTime(iso: string, timezone: string): string {
  try {
    return new Date(iso).toLocaleString('id-ID', {
      timeZone: timezone,
      dateStyle: 'short',
      timeStyle: 'medium',
    })
  } catch {
    return iso
  }
}

function conflictHeadline(item: OfflineScanItem): string {
  if (item.serverResult?.result === 'checked_out') {
    return 'Keputusan server: Peserta sudah check-out'
  }
  return 'Keputusan server: Sudah check-in di perangkat lain'
}

export default function OfflineCheckInPanel({
  timezone,
  isOnline,
  isSyncing,
  items,
  summary,
  onSyncNow,
  onRetryItem,
  onDismissItem,
  onClearSynced,
  onClearConflicts,
}: OfflineCheckInPanelProps) {
  const conflicts = items.filter((item) => item.status === 'conflict')
  const pending = items.filter((item) => item.status === 'pending')
  const failed = items.filter((item) => item.status === 'failed')
  const synced = items.filter((item) => item.status === 'synced')

  return (
    <div className="grid gap-3">
      <div
        role="status"
        aria-live="polite"
        className={
          isOnline
            ? 'flex flex-wrap items-center justify-between gap-2 rounded-lg border border-emerald-200 bg-emerald-50/70 px-4 py-2.5 text-sm text-emerald-950 dark:border-emerald-900 dark:bg-emerald-950/40 dark:text-emerald-100'
            : 'flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-950 dark:border-amber-800 dark:bg-amber-950/50 dark:text-amber-100'
        }
      >
        <div className="flex items-center gap-2 font-medium">
          {isOnline ? (
            <Wifi className="size-4 shrink-0" />
          ) : (
            <WifiOff className="size-4 shrink-0" />
          )}
          <span>
            {isOnline
              ? 'Terhubung ke server'
              : 'Mode offline — scan disimpan sementara & disinkronkan otomatis saat terhubung'}
          </span>
        </div>
        {isOnline && isSyncing && (
          <span className="inline-flex items-center gap-1.5 text-xs font-medium">
            <RefreshCw className="size-3.5 animate-spin" />
            Menyinkronkan antrean…
          </span>
        )}
      </div>

      {summary.total > 0 && (
        <div className="grid gap-3 rounded-lg border bg-card p-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-2 text-sm">
              <strong className="font-semibold">Antrean Offline</strong>
              {summary.pending > 0 && (
                <Badge variant="secondary">Menunggu: {summary.pending}</Badge>
              )}
              {summary.conflict > 0 && (
                <Badge className="bg-amber-100 text-amber-950 hover:bg-amber-100 dark:bg-amber-900/60 dark:text-amber-100">
                  Konflik: {summary.conflict}
                </Badge>
              )}
              {summary.failed > 0 && <Badge variant="destructive">Gagal: {summary.failed}</Badge>}
              {summary.synced > 0 && <Badge variant="outline">Tersinkron: {summary.synced}</Badge>}
            </div>
            <div className="flex flex-wrap items-center gap-2">
              {summary.pending > 0 && (
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={!isOnline || isSyncing}
                  onClick={onSyncNow}
                >
                  <RefreshCw className={isSyncing ? 'animate-spin' : undefined} />
                  Sinkronkan
                </Button>
              )}
              {summary.conflict > 0 && (
                <Button type="button" size="sm" variant="ghost" onClick={onClearConflicts}>
                  Tutup konflik
                </Button>
              )}
              {summary.synced > 0 && (
                <Button type="button" size="sm" variant="ghost" onClick={onClearSynced}>
                  Bersihkan tersinkron
                </Button>
              )}
            </div>
          </div>

          {conflicts.length > 0 && (
            <div className="grid gap-2" aria-label="Konflik sinkronisasi check-in">
              {conflicts.map((item) => (
                <article
                  key={item.id}
                  role="alert"
                  className="grid gap-1.5 rounded-lg border border-amber-300 bg-amber-50 p-3 text-sm text-amber-950 dark:border-amber-800 dark:bg-amber-950/50 dark:text-amber-100"
                >
                  <div className="flex items-start justify-between gap-2">
                    <div className="flex items-center gap-1.5 font-semibold">
                      <AlertTriangle className="size-4 shrink-0" />
                      <span>{conflictHeadline(item)}</span>
                    </div>
                    <Button
                      type="button"
                      size="icon"
                      variant="ghost"
                      className="size-7 shrink-0"
                      aria-label={`Tutup konflik ${item.serverResult?.name || item.label}`}
                      onClick={() => onDismissItem(item.id)}
                    >
                      <X className="size-4" />
                    </Button>
                  </div>
                  <p className="font-bold">{item.serverResult?.name || item.label}</p>
                  <p className="text-xs opacity-90">
                    {item.serverResult?.message ||
                      'Scan lokal ditolak karena status terbaru sudah tercatat di server.'}
                  </p>
                  <p className="text-xs opacity-85">
                    {[
                      item.serverResult?.checked_at
                        ? `Waktu server: ${formatTime(item.serverResult.checked_at, timezone)}`
                        : '',
                      item.serverResult?.gate ? `Gerbang server: ${item.serverResult.gate}` : '',
                      item.serverResult?.session_title
                        ? `Sesi: ${item.serverResult.session_title}`
                        : '',
                    ]
                      .filter(Boolean)
                      .join(' · ')}
                  </p>
                  <p className="font-mono text-[11px] opacity-75">
                    Scan lokal: {formatTime(item.queuedAt, timezone)}
                    {item.gate ? ` · Gerbang lokal: ${item.gate}` : ''} · ID {item.id.slice(0, 8)}
                  </p>
                </article>
              ))}
            </div>
          )}

          {pending.length > 0 && (
            <ul className="grid gap-1.5" aria-label="Scan sementara menunggu sinkronisasi">
              {pending.map((item) => (
                <li
                  key={item.id}
                  className="flex flex-wrap items-center justify-between gap-2 rounded-md border bg-muted/40 px-3 py-2 text-xs"
                >
                  <div className="grid gap-0.5">
                    <span className="inline-flex items-center gap-1.5 font-medium">
                      <Clock className="size-3.5 text-muted-foreground" />
                      {item.label} · Sementara (menunggu koneksi)
                    </span>
                    <span className="text-muted-foreground">
                      {formatTime(item.queuedAt, timezone)}
                      {item.gate ? ` · Gerbang: ${item.gate}` : ''} · ID {item.id.slice(0, 8)}
                    </span>
                    {item.errorMessage && (
                      <span className="text-amber-700 dark:text-amber-300">
                        {item.errorMessage}
                      </span>
                    )}
                  </div>
                  <Button
                    type="button"
                    size="icon"
                    variant="ghost"
                    className="size-7"
                    aria-label={`Hapus scan sementara ${item.label}`}
                    onClick={() => onDismissItem(item.id)}
                  >
                    <Trash2 className="size-3.5" />
                  </Button>
                </li>
              ))}
            </ul>
          )}

          {failed.length > 0 && (
            <ul className="grid gap-1.5" aria-label="Scan gagal disinkronkan">
              {failed.map((item) => (
                <li
                  key={item.id}
                  role="alert"
                  className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-destructive/40 bg-destructive/5 px-3 py-2 text-xs"
                >
                  <div className="grid gap-0.5">
                    <span className="font-semibold text-destructive">Gagal: {item.label}</span>
                    <span className="text-muted-foreground">
                      {item.errorMessage || 'Permintaan ditolak server.'}
                    </span>
                  </div>
                  <div className="flex items-center gap-1">
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() => onRetryItem(item.id)}
                    >
                      Coba lagi
                    </Button>
                    <Button
                      type="button"
                      size="icon"
                      variant="ghost"
                      className="size-7"
                      aria-label={`Hapus scan gagal ${item.label}`}
                      onClick={() => onDismissItem(item.id)}
                    >
                      <Trash2 className="size-3.5" />
                    </Button>
                  </div>
                </li>
              ))}
            </ul>
          )}

          {synced.length > 0 && (
            <ul className="grid gap-1" aria-label="Scan offline tersinkron">
              {synced.map((item) => (
                <li
                  key={item.id}
                  className="flex items-center justify-between gap-2 rounded-md bg-emerald-50/60 px-3 py-1.5 text-xs text-emerald-950 dark:bg-emerald-950/30 dark:text-emerald-100"
                >
                  <span className="inline-flex items-center gap-1.5 truncate">
                    <CheckCircle2 className="size-3.5 shrink-0" />
                    <strong className="truncate">{item.serverResult?.name || item.label}</strong>
                    <span className="opacity-75">tersinkron</span>
                  </span>
                  <Button
                    type="button"
                    size="icon"
                    variant="ghost"
                    className="size-6 shrink-0"
                    aria-label={`Tutup riwayat sinkron ${item.serverResult?.name || item.label}`}
                    onClick={() => onDismissItem(item.id)}
                  >
                    <X className="size-3" />
                  </Button>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </div>
  )
}
