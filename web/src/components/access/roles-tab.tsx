import { useMutation, useQuery } from '@tanstack/react-query'
import { MoreHorizontal, Plus } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { LoadingState } from '@/components/block/common/loading-state'
import SimpleAlertDialog from '@/components/block/common/simple-alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { AccessRole } from '@/lib/api/models/access'
import { accessQueries } from '@/lib/api/queries/access'
import { cn } from '@/lib/utils'

import { PermissionMatrix } from './permission-matrix'
import { RoleFormDialog, type RoleFormMode } from './role-form-dialog'
import type { AccessActor } from './use-access-actor'

/** Why `role` cannot be deleted, or '' when it can (plan §2.4). */
function deleteBlocker(role: AccessRole) {
  if (role.is_system) return 'Peran sistem tidak dapat dihapus.'
  if (role.user_count > 0) return 'Pindahkan penggunanya ke peran lain terlebih dahulu.'
  return ''
}

export function RolesTab({ actor }: { actor: AccessActor }) {
  const rolesQuery = useQuery(accessQueries.roles)
  const groupsQuery = useQuery(accessQueries.permissions)
  const remove = useMutation(accessQueries.deleteRole)
  const [selectedId, setSelectedId] = useState('')
  const [form, setForm] = useState<RoleFormMode>()
  const [deleting, setDeleting] = useState<AccessRole>()

  const roles = rolesQuery.data ?? []
  const selected = roles.find((role) => role.id === selectedId) ?? roles[0]
  const canManage = actor.can('roles.manage')

  function confirmDelete(role: AccessRole) {
    remove.mutate(role.id, {
      onSuccess: () => {
        toast.success(`Peran ${role.name} dihapus.`)
        if (role.id === selectedId) setSelectedId('')
      },
      onError: (error) => toast.error(axiosErrorMessage(error)),
    })
  }

  if (rolesQuery.isPending || groupsQuery.isPending) {
    return <LoadingState label="Memuat peran dan izin…" />
  }
  if (rolesQuery.isError || groupsQuery.isError) {
    return (
      <p role="alert" className="rounded-xl border border-destructive p-4 text-sm text-destructive">
        Gagal memuat peran: {axiosErrorMessage(rolesQuery.error ?? groupsQuery.error)}
      </p>
    )
  }

  return (
    <section className="grid items-start gap-6 lg:grid-cols-[18rem_minmax(0,1fr)]">
      <div className="grid gap-2">
        {canManage && (
          <Button className="justify-self-start" onClick={() => setForm({ kind: 'create' })}>
            <Plus />
            Tambah peran
          </Button>
        )}
        {roles.map((role) => (
          <div
            key={role.id}
            className={cn(
              'flex items-center gap-1 rounded-xl border bg-card p-1 shadow-xs',
              role.id === selected?.id && 'border-primary',
            )}
          >
            <Button
              variant="ghost"
              className="h-auto min-w-0 flex-1 flex-col items-start gap-1 py-2 text-left"
              aria-pressed={role.id === selected?.id}
              onClick={() => setSelectedId(role.id)}
            >
              <span className="flex flex-wrap items-center gap-1.5 font-medium">
                {role.name}
                {role.is_superuser && (
                  <Badge variant="warning" appearance="light" size="xs">
                    Super user
                  </Badge>
                )}
                {role.is_system && !role.is_superuser && (
                  <Badge variant="secondary" appearance="light" size="xs">
                    Sistem
                  </Badge>
                )}
              </span>
              <span className="text-xs font-normal text-muted-foreground tabular-nums">
                {role.user_count} pengguna
              </span>
            </Button>
            {canManage && (
              <RoleMenu
                role={role}
                canRename={!role.is_system || actor.isSuperuser}
                onRename={() => setForm({ kind: 'rename', role })}
                onDuplicate={() => setForm({ kind: 'duplicate', role })}
                onDelete={() => setDeleting(role)}
              />
            )}
          </div>
        ))}
      </div>

      {selected && (
        <PermissionMatrix
          key={`${selected.id}:${selected.updated_at}`}
          role={selected}
          groups={groupsQuery.data}
          actor={actor}
        />
      )}

      {form && <RoleFormDialog mode={form} roles={roles} onClose={() => setForm(undefined)} />}
      <SimpleAlertDialog
        open={deleting !== undefined}
        onOpenChange={(open) => !open && setDeleting(undefined)}
        title={`Hapus peran ${deleting?.name ?? ''}?`}
        description="Peran dan matriks izinnya dihapus permanen. Tindakan ini tercatat di log audit."
        cancelText="Batal"
        confirmText="Hapus"
        onConfirm={() => deleting && confirmDelete(deleting)}
      />
    </section>
  )
}

function RoleMenu({
  role,
  canRename,
  onRename,
  onDuplicate,
  onDelete,
}: {
  role: AccessRole
  canRename: boolean
  onRename: () => void
  onDuplicate: () => void
  onDelete: () => void
}) {
  const blocker = deleteBlocker(role)
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="icon" aria-label={`Aksi untuk peran ${role.name}`}>
          <MoreHorizontal />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="min-w-52">
        <DropdownMenuItem disabled={!canRename} onClick={onRename}>
          Ganti nama
        </DropdownMenuItem>
        {!role.is_superuser && <DropdownMenuItem onClick={onDuplicate}>Duplikat</DropdownMenuItem>}
        <DropdownMenuSeparator />
        <DropdownMenuItem variant="destructive" disabled={blocker !== ''} onClick={onDelete}>
          <span className="grid gap-0.5">
            Hapus
            {blocker && <span className="text-xs text-muted-foreground">{blocker}</span>}
          </span>
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
