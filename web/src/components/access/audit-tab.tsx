import { useInfiniteQuery } from '@tanstack/react-query'
import { X } from 'lucide-react'
import { useState } from 'react'

import EmptyState from '@/components/block/common/empty-state'
import { LoadingState } from '@/components/block/common/loading-state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { AccessAuditLog } from '@/lib/api/models/access'
import { accessQueries } from '@/lib/api/queries/access'
import { formatDateTime } from '@/lib/date'

import { auditActionLabel } from './labels'

function auditActorLabel(log: AccessAuditLog): string {
  const actor = log.actor_name || 'Sistem'
  if (!log.api_key_name) return actor
  return `${actor} lewat kunci ${log.api_key_name}`
}

export function AuditTab({
  target,
  onClearTarget,
}: {
  /** Limits the log to one target (e.g. a user picked on the Pengguna tab). */
  target?: string
  onClearTarget: () => void
}) {
  const auditQuery = useInfiniteQuery(accessQueries.audit({ target }))
  const [detail, setDetail] = useState<AccessAuditLog>()
  const logs = auditQuery.data?.pages.flatMap((page) => page.items) ?? []

  return (
    <section className="grid gap-3">
      {target && (
        <div className="flex items-center gap-2 text-sm">
          <Badge variant="secondary" appearance="light">
            Difilter untuk satu target
          </Badge>
          <Button variant="ghost" size="sm" onClick={onClearTarget}>
            <X />
            Hapus filter
          </Button>
        </div>
      )}

      {auditQuery.isPending && <LoadingState label="Memuat log audit…" />}
      {auditQuery.isError && (
        <p
          role="alert"
          className="rounded-xl border border-destructive p-4 text-sm text-destructive"
        >
          Gagal memuat log audit: {axiosErrorMessage(auditQuery.error)}
        </p>
      )}
      {auditQuery.isSuccess && logs.length === 0 && (
        <EmptyState framed title="Belum ada perubahan akses yang tercatat" />
      )}

      {logs.map((log) => (
        <article
          key={log.id}
          className="flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-card p-4 text-sm shadow-xs"
        >
          <div className="grid min-w-0 gap-0.5">
            <p className="font-medium">{auditActionLabel(log.action)}</p>
            <p className="text-xs text-muted-foreground wrap-anywhere">
              {auditActorLabel(log)} → {log.target_label || log.target_id} ·{' '}
              {formatDateTime(log.created_at)}
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={() => setDetail(log)}>
            Detail
          </Button>
        </article>
      ))}

      {auditQuery.hasNextPage && (
        <Button
          variant="outline"
          className="justify-self-center"
          disabled={auditQuery.isFetchingNextPage}
          onClick={() => void auditQuery.fetchNextPage()}
        >
          Muat lebih banyak
        </Button>
      )}

      <Sheet open={detail !== undefined} onOpenChange={(open) => !open && setDetail(undefined)}>
        <SheetContent className="overflow-y-auto sm:max-w-lg">
          {detail && (
            <>
              <SheetHeader>
                <SheetTitle>{auditActionLabel(detail.action)}</SheetTitle>
                <SheetDescription>
                  {auditActorLabel(detail)} · {formatDateTime(detail.created_at)}
                </SheetDescription>
              </SheetHeader>
              <div className="grid gap-4 px-4 pb-4 text-sm">
                <p className="text-muted-foreground wrap-anywhere">
                  Target: {detail.target_type} {detail.target_label || detail.target_id}
                  <br />
                  ID permintaan: {detail.request_id || '–'}
                </p>
                <JsonBlock title="Sebelum" value={detail.before} />
                <JsonBlock title="Sesudah" value={detail.after} />
              </div>
            </>
          )}
        </SheetContent>
      </Sheet>
    </section>
  )
}

function JsonBlock({ title, value }: { title: string; value: unknown }) {
  return (
    <div className="grid gap-1">
      <p className="font-medium">{title}</p>
      <pre className="overflow-x-auto rounded-lg bg-muted p-3 text-xs">
        {value == null ? '–' : JSON.stringify(value, null, 2)}
      </pre>
    </div>
  )
}
