import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { KeyRound, Plus } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'

import EmptyState from '@/components/block/common/empty-state'
import { LoadingState } from '@/components/block/common/loading-state'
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
import { Badge, type BadgeProps } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { apiKeyStatus, formatExpiryDate, isStale, type APIKeyStatus } from '@/lib/api-key-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { APIKey, APIKeyCreated } from '@/lib/api/models/api-key'
import { accessKeys } from '@/lib/api/queries/access'
import { apiKeyKeys, apiKeyQueries } from '@/lib/api/queries/api-key'
import { formatDateTime } from '@/lib/date'

import { APIKeyCreatedDialog } from './api-key-created-dialog'
import { APIKeyFormDialog } from './api-key-form-dialog'
import { keyScopeLabel } from './key-scopes'

const STATUS_BADGE: Record<APIKeyStatus, { label: string; variant: BadgeProps['variant'] }> = {
  active: { label: 'Aktif', variant: 'success' },
  expired: { label: 'Kedaluwarsa', variant: 'secondary' },
  revoked: { label: 'Dicabut', variant: 'destructive' },
}

function isNotFoundError(error: unknown): boolean {
  const status = (error as { response?: { status?: number } } | undefined)?.response?.status
  return status === 404
}

export function APIKeysSection() {
  const queryClient = useQueryClient()
  const keysQuery = useQuery(apiKeyQueries.list)
  const revokeMutation = useMutation(apiKeyQueries.revoke)
  const [formOpen, setFormOpen] = useState(false)
  const [createdKey, setCreatedKey] = useState<APIKeyCreated | null>(null)
  const [revokeTarget, setRevokeTarget] = useState<APIKey | null>(null)
  const [revokeError, setRevokeError] = useState<string | null>(null)
  const sectionRef = useRef<HTMLDivElement | null>(null)
  const lastTriggerRef = useRef<HTMLButtonElement | null>(null)
  const createButtonRef = useRef<HTMLButtonElement | null>(null)
  const retryButtonRef = useRef<HTMLButtonElement | null>(null)
  const openedCreatedRef = useRef(false)

  const keys = keysQuery.data ?? []

  function restoreFocus(event: Event) {
    event.preventDefault()
    if (lastTriggerRef.current?.isConnected && !lastTriggerRef.current.disabled) {
      lastTriggerRef.current.focus()
      return
    }
    if (createButtonRef.current && !createButtonRef.current.disabled) {
      createButtonRef.current.focus()
      return
    }
    if (retryButtonRef.current && !retryButtonRef.current.disabled) {
      retryButtonRef.current.focus()
      return
    }
    sectionRef.current?.focus()
  }

  function handleOpenForm(trigger: HTMLButtonElement) {
    lastTriggerRef.current = trigger
    openedCreatedRef.current = false
    setFormOpen(true)
  }

  function handleCreated(created: APIKeyCreated) {
    openedCreatedRef.current = true
    setFormOpen(false)
    setCreatedKey(created)
  }

  function handleFormCloseAutoFocus(event: Event) {
    if (openedCreatedRef.current) return
    restoreFocus(event)
  }

  function handleOpenRevoke(key: APIKey, trigger: HTMLButtonElement) {
    lastTriggerRef.current = trigger
    setRevokeError(null)
    setRevokeTarget(key)
  }

  function handleCloseRevoke(open: boolean) {
    if (open || revokeMutation.isPending) return
    setRevokeError(null)
    setRevokeTarget(null)
  }

  function confirmRevoke() {
    if (!revokeTarget || revokeMutation.isPending) return
    const target = revokeTarget
    setRevokeError(null)
    revokeMutation.mutate(target.id, {
      onSuccess: () => {
        toast.success(`Kunci "${target.name}" dicabut.`)
        setRevokeTarget(null)
      },
      onError: (error) => {
        if (isNotFoundError(error)) {
          void queryClient.invalidateQueries({ queryKey: apiKeyKeys.all })
          void queryClient.invalidateQueries({ queryKey: accessKeys.all })
          setRevokeTarget(null)
          toast.info('Kunci ini sudah dicabut.')
          return
        }
        setRevokeError(axiosErrorMessage(error))
      },
    })
  }

  return (
    <div ref={sectionRef} tabIndex={-1} className="grid min-w-0 gap-4 focus:outline-none">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-xs text-muted-foreground">
          {keysQuery.isSuccess ? `${keys.length} kunci terdaftar` : 'Mengelola akses server MCP.'}
        </p>
        {keysQuery.isSuccess && keys.length > 0 && (
          <Button
            ref={createButtonRef}
            type="button"
            size="sm"
            onClick={(event) => handleOpenForm(event.currentTarget)}
          >
            <Plus />
            Buat kunci
          </Button>
        )}
      </div>

      {keysQuery.isPending && <LoadingState label="Memuat kunci API…" />}

      {keysQuery.isError && (
        <div
          role="alert"
          className="grid justify-items-start gap-3 rounded-xl border border-destructive p-4 text-sm text-destructive"
        >
          <p>Gagal memuat kunci API. {axiosErrorMessage(keysQuery.error)}</p>
          <Button
            ref={retryButtonRef}
            type="button"
            variant="outline"
            size="sm"
            disabled={keysQuery.isFetching}
            onClick={() => void keysQuery.refetch()}
          >
            Coba lagi
          </Button>
        </div>
      )}

      {keysQuery.isSuccess && keys.length === 0 && (
        <EmptyState
          framed
          icon={KeyRound}
          title="Belum ada kunci API"
          description="Buat kunci pertama untuk menghubungkan agent AI melalui MCP."
          action={
            <Button
              ref={createButtonRef}
              type="button"
              size="sm"
              onClick={(event) => handleOpenForm(event.currentTarget)}
            >
              <Plus />
              Buat kunci
            </Button>
          }
        />
      )}

      {keysQuery.isSuccess && keys.length > 0 && (
        <Table className="min-w-[760px] [&_td]:px-3 [&_th]:px-3">
          <TableHeader>
            <TableRow>
              <TableHead className="min-w-36">Nama</TableHead>
              <TableHead>Awalan</TableHead>
              <TableHead>Hak</TableHead>
              <TableHead>Pembuat</TableHead>
              <TableHead>Terakhir dipakai</TableHead>
              <TableHead>Masa berlaku</TableHead>
              <TableHead>Status</TableHead>
              <TableHead sticky className="text-right">
                Aksi
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {keys.map((key) => {
              const status = apiKeyStatus(key)
              const badge = STATUS_BADGE[status]
              const stale = isStale(key)
              return (
                <TableRow key={key.id}>
                  <TableCell className="min-w-36 max-w-52 font-medium break-words">
                    {key.name}
                  </TableCell>
                  <TableCell className="font-mono text-xs whitespace-nowrap">
                    {key.key_prefix}
                  </TableCell>
                  <TableCell className="whitespace-nowrap">
                    <div className="flex flex-wrap gap-1">
                      {key.scopes.map((scope) => (
                        <Badge key={scope} variant="outline" size="sm" title={scope}>
                          {keyScopeLabel(scope)}
                        </Badge>
                      ))}
                    </div>
                  </TableCell>
                  <TableCell className="break-words">{key.created_by_name || '–'}</TableCell>
                  <TableCell className="text-xs whitespace-nowrap tabular-nums">
                    {key.last_used_at ? formatDateTime(key.last_used_at) : 'Belum pernah'}
                  </TableCell>
                  <TableCell className="text-xs whitespace-nowrap">
                    {key.expires_at ? (
                      formatExpiryDate(key.expires_at)
                    ) : (
                      <Badge variant="warning" appearance="light" size="sm">
                        Tanpa kedaluwarsa
                      </Badge>
                    )}
                  </TableCell>
                  <TableCell>
                    <div className="flex flex-wrap gap-1">
                      <Badge variant={badge.variant} appearance="light" size="sm">
                        {badge.label}
                      </Badge>
                      {stale && (
                        <Badge variant="warning" appearance="light" size="sm">
                          Lama tidak dipakai
                        </Badge>
                      )}
                    </div>
                  </TableCell>
                  <TableCell sticky className="text-right">
                    {status === 'active' ? (
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        aria-label={`Cabut kunci ${key.name}`}
                        onClick={(event) => handleOpenRevoke(key, event.currentTarget)}
                      >
                        Cabut
                      </Button>
                    ) : (
                      <span className="text-muted-foreground">
                        –<span className="sr-only">Tidak ada aksi</span>
                      </span>
                    )}
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      )}

      <APIKeyFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        onCreated={handleCreated}
        onCloseAutoFocus={handleFormCloseAutoFocus}
      />

      <APIKeyCreatedDialog
        created={createdKey}
        onClose={() => setCreatedKey(null)}
        onCloseAutoFocus={restoreFocus}
      />

      <AlertDialog open={revokeTarget !== null} onOpenChange={handleCloseRevoke}>
        <AlertDialogContent
          className="w-[calc(100%-2rem)] max-w-lg rounded-lg"
          onCloseAutoFocus={restoreFocus}
        >
          <AlertDialogHeader>
            <AlertDialogTitle>
              {revokeTarget ? `Cabut kunci "${revokeTarget.name}"?` : 'Cabut kunci?'}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {revokeTarget
                ? `Integrasi yang memakai kunci ${revokeTarget.key_prefix} akan langsung ditolak. Tindakan ini tidak dapat dibatalkan.`
                : ''}
            </AlertDialogDescription>
          </AlertDialogHeader>
          {revokeError && (
            <p role="alert" className="text-sm text-destructive">
              Gagal mencabut kunci API. {revokeError}
            </p>
          )}
          <AlertDialogFooter>
            <AlertDialogCancel disabled={revokeMutation.isPending}>Batal</AlertDialogCancel>
            <AlertDialogAction
              variant="destructive"
              disabled={revokeMutation.isPending}
              onClick={(event) => {
                event.preventDefault()
                confirmRevoke()
              }}
            >
              {revokeMutation.isPending ? 'Mencabut…' : 'Cabut'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
