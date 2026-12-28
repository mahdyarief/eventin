import { useMutation, useQuery } from '@tanstack/react-query'
import { Ban, Copy, Link2, Plus, RefreshCw } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { EventInvite, InviteCreateResult } from '@/lib/api/models/invite'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

function inviteStatusMeta(invite: EventInvite) {
  if (invite.revoked_at) return { label: 'Dicabut', cls: 'bg-red-100 text-red-900' }
  if (invite.expires_at && new Date(invite.expires_at) <= new Date())
    return { label: 'Kedaluwarsa', cls: 'bg-muted text-muted-foreground' }
  if (invite.remaining_uses <= 0) return { label: 'Habis', cls: 'bg-amber-100 text-amber-900' }
  return { label: 'Aktif', cls: 'bg-teal-100 text-teal-900' }
}

function formatExpiry(value: string | null | undefined, timezone: string) {
  if (!value) return 'Tanpa batas'
  return new Date(value).toLocaleString('id-ID', {
    timeZone: timezone,
    dateStyle: 'short',
    timeStyle: 'short',
  })
}

async function copyText(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    toast.success(`${label} disalin`)
  } catch {
    toast.error(`Gagal menyalin ${label.toLowerCase()}.`)
  }
}

export function InviteManager({ event }: { event: ManagedEvent }) {
  const list = useQuery(adminEventQueries.invites(event.id))
  const create = useMutation(adminEventQueries.createInvite(event.id))
  const revoke = useMutation(adminEventQueries.revokeInvite(event.id))
  const [formOpen, setFormOpen] = useState(false)
  const [label, setLabel] = useState('')
  const [code, setCode] = useState('')
  const [maxUses, setMaxUses] = useState('1')
  const [expiresAt, setExpiresAt] = useState('')
  const [created, setCreated] = useState<InviteCreateResult>()
  const invites = list.data ?? []

  function resetForm() {
    setLabel('')
    setCode('')
    setMaxUses('1')
    setExpiresAt('')
  }

  function handleCreate(e: React.FormEvent) {
    e.preventDefault()
    const parsedMax = Number(maxUses || 1)
    if (!Number.isInteger(parsedMax) || parsedMax < 1 || parsedMax > 1000) {
      toast.error('Batas penggunaan harus antara 1 dan 1000.')
      return
    }
    create.mutate(
      {
        label: label.trim(),
        code: code.trim() || undefined,
        max_uses: parsedMax,
        expires_at: expiresAt ? new Date(expiresAt).toISOString() : null,
      },
      {
        onSuccess: (res) => {
          setCreated(res)
          resetForm()
          setFormOpen(false)
          toast.success('Undangan dibuat')
        },
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  function handleRevoke(invite: EventInvite) {
    revoke.mutate(invite.id, {
      onSuccess: () => toast.success(`Undangan ${invite.code} dicabut`),
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  return (
    <div className="flex flex-col gap-5 px-5 pb-6">
      {created && (
        <div className="grid gap-2 rounded-xl border border-teal-200 bg-teal-50 p-4 text-sm dark:border-teal-900 dark:bg-teal-950/30">
          <p className="font-semibold text-teal-900 dark:text-teal-200">
            Undangan siap dibagikan — simpan tautan unik ini sekarang
          </p>
          <div className="flex flex-wrap items-center gap-2">
            <code className="rounded bg-white px-2.5 py-1 text-xs font-bold dark:bg-black/30">
              {created.invite.code}
            </code>
            <Button
              size="sm"
              variant="outline"
              onClick={() => void copyText(created.invite.code, 'Kode')}
            >
              <Copy />
              Salin kode
            </Button>
            <Button
              size="sm"
              variant="outline"
              onClick={() => void copyText(created.invite_url, 'Tautan')}
            >
              <Copy />
              Salin tautan
            </Button>
          </div>
          <p className="text-xs break-all text-muted-foreground">{created.invite_url}</p>
        </div>
      )}

      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm text-muted-foreground">
          Total: <strong>{invites.length}</strong> undangan
        </p>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            disabled={list.isFetching}
            onClick={() => void list.refetch()}
          >
            <RefreshCw className={list.isFetching ? 'animate-spin' : ''} />
            Muat ulang
          </Button>
          <Button
            size="sm"
            onClick={() => {
              resetForm()
              setFormOpen(true)
            }}
          >
            <Plus />
            Buat undangan
          </Button>
        </div>
      </div>

      <Dialog
        open={formOpen}
        onOpenChange={(open) => {
          if (!open && !create.isPending) setFormOpen(false)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Link2 className="size-4" />
              Buat undangan baru
            </DialogTitle>
            <DialogDescription>
              Buat kode atau tautan undangan khusus dengan batas pemakaian tertentu.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleCreate} className="grid gap-4">
            <div className="grid gap-3 sm:grid-cols-2">
              <label className="grid gap-1 text-xs font-medium">
                Label / penerima (opsional)
                <Input
                  value={label}
                  onChange={(e) => setLabel(e.target.value)}
                  placeholder="Mis. Keluarga Bani Adam"
                  maxLength={150}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Kode kustom (opsional)
                <Input
                  value={code}
                  onChange={(e) => setCode(e.target.value.toUpperCase())}
                  placeholder="Otomatis jika kosong"
                  maxLength={32}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Batas penggunaan
                <Input
                  required
                  type="number"
                  min={1}
                  max={1000}
                  value={maxUses}
                  onChange={(e) => setMaxUses(e.target.value)}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Kedaluwarsa (opsional)
                <Input
                  type="datetime-local"
                  value={expiresAt}
                  onChange={(e) => setExpiresAt(e.target.value)}
                />
              </label>
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={create.isPending}
                onClick={() => setFormOpen(false)}
              >
                Batal
              </Button>
              <Button type="submit" disabled={create.isPending}>
                <Plus />
                {create.isPending ? 'Membuat…' : 'Buat undangan'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {list.error && (
        <p
          role="alert"
          className="rounded-lg border border-destructive p-3 text-sm text-destructive"
        >
          {axiosErrorMessage(list.error)}
        </p>
      )}
      {!list.error && list.isPending && (
        <p role="status" className="text-sm text-muted-foreground">
          Memuat undangan…
        </p>
      )}
      {!list.error && !list.isPending && invites.length === 0 && (
        <p className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
          Belum ada kode undangan untuk acara ini.
        </p>
      )}

      {invites.length > 0 && (
        <div className="overflow-x-auto rounded-xl border">
          <table className="w-full text-left text-sm">
            <thead className="border-b bg-muted/40 text-xs text-muted-foreground">
              <tr>
                <th className="px-3 py-2.5">Kode & Label</th>
                <th className="px-3 py-2.5">Pemakaian</th>
                <th className="px-3 py-2.5">Kedaluwarsa</th>
                <th className="px-3 py-2.5">Status</th>
                <th className="px-3 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {invites.map((invite) => {
                const meta = inviteStatusMeta(invite)
                return (
                  <tr key={invite.id}>
                    <td className="px-3 py-2.5">
                      <div className="font-mono text-xs font-bold">{invite.code}</div>
                      {invite.label && (
                        <div className="text-xs text-muted-foreground wrap-anywhere">
                          {invite.label}
                        </div>
                      )}
                    </td>
                    <td className="px-3 py-2.5 text-xs tabular-nums">
                      {invite.used_count} / {invite.max_uses}
                    </td>
                    <td className="px-3 py-2.5 text-xs text-muted-foreground tabular-nums">
                      {formatExpiry(invite.expires_at, event.timezone)}
                    </td>
                    <td className="px-3 py-2.5">
                      <span
                        className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${meta.cls}`}
                      >
                        {meta.label}
                      </span>
                    </td>
                    <td className="px-3 py-2.5 text-right">
                      <div className="flex justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => void copyText(invite.code, 'Kode')}
                        >
                          <Copy />
                        </Button>
                        {!invite.revoked_at && (
                          <Button
                            variant="ghost"
                            size="sm"
                            className="text-destructive hover:text-destructive"
                            disabled={revoke.isPending}
                            onClick={() => handleRevoke(invite)}
                          >
                            <Ban />
                            Cabut
                          </Button>
                        )}
                      </div>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
