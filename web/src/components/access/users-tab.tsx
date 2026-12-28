import { useMutation, useQuery } from '@tanstack/react-query'
import { ChevronLeft, ChevronRight, MoreHorizontal, Plus, Search } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import SimpleAlertDialog from '@/components/block/common/simple-alert-dialog'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { AccessUserFilter } from '@/lib/api/dtos/access'
import type { AccessUser, AccessUserStatus } from '@/lib/api/models/access'
import { accessQueries } from '@/lib/api/queries/access'

import { initials } from './labels'
import type { AccessActor } from './use-access-actor'
import { UserCreateDialog } from './user-create-dialog'
import { UserRoleDialog } from './user-role-dialog'

const ALL = '__all__'

export function UsersTab({
  actor,
  canViewLog,
  onViewLog,
}: {
  actor: AccessActor
  canViewLog: boolean
  onViewLog: (userId: string) => void
}) {
  const [filter, setFilter] = useState<AccessUserFilter>({ page: 1 })
  const [searchInput, setSearchInput] = useState('')
  const [editing, setEditing] = useState<AccessUser>()
  const [disabling, setDisabling] = useState<AccessUser>()
  const [creating, setCreating] = useState(false)

  const usersQuery = useQuery(accessQueries.users(filter))
  const rolesQuery = useQuery(accessQueries.roles)
  const status = useMutation(accessQueries.updateUser)
  const roles = rolesQuery.data ?? []
  const users = usersQuery.data?.data ?? []
  const total = usersQuery.data?.metadata.total ?? 0
  const limit = usersQuery.data?.metadata.per_page || users.length || 1
  const page = filter.page ?? 1
  const canManage = actor.can('users.manage')

  const applyFilter = (next: Partial<AccessUserFilter>) =>
    setFilter((current) => ({ ...current, ...next, page: next.page ?? 1 }))

  function setDisabled(user: AccessUser, disabled: boolean) {
    status.mutate(
      { id: user.id, disabled },
      {
        onSuccess: () =>
          toast.success(disabled ? `${user.name} dinonaktifkan.` : `${user.name} diaktifkan.`),
        onError: (error) => toast.error(axiosErrorMessage(error)),
      },
    )
  }

  return (
    <section className="grid gap-4">
      {canManage && (
        <Button className="justify-self-end" onClick={() => setCreating(true)}>
          <Plus />
          Tambah pengguna
        </Button>
      )}
      <div className="grid gap-3 rounded-2xl border bg-card p-4 shadow-xs md:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)_minmax(0,1fr)]">
        <form
          className="flex gap-2"
          onSubmit={(event) => {
            event.preventDefault()
            applyFilter({ q: searchInput.trim() || undefined })
          }}
        >
          <Input
            type="search"
            aria-label="Cari pengguna"
            placeholder="Cari nama atau email"
            maxLength={120}
            value={searchInput}
            onChange={(event) => setSearchInput(event.target.value)}
          />
          <Button type="submit" variant="outline">
            <Search />
            Cari
          </Button>
        </form>
        <Select
          value={filter.role ?? ALL}
          onValueChange={(value) => applyFilter({ role: value === ALL ? undefined : value })}
        >
          <SelectTrigger aria-label="Filter peran">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>Semua peran</SelectItem>
            {roles.map((role) => (
              <SelectItem key={role.id} value={role.key}>
                {role.name}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Select
          value={filter.status ?? ALL}
          onValueChange={(value) =>
            applyFilter({ status: value === ALL ? undefined : (value as AccessUserStatus) })
          }
        >
          <SelectTrigger aria-label="Filter status">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={ALL}>Semua status</SelectItem>
            <SelectItem value="active">Aktif</SelectItem>
            <SelectItem value="disabled">Nonaktif</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {usersQuery.isPending && (
        <p role="status" className="text-sm text-muted-foreground">
          Memuat pengguna…
        </p>
      )}
      {usersQuery.isError && (
        <p
          role="alert"
          className="rounded-xl border border-destructive p-4 text-sm text-destructive"
        >
          Gagal memuat pengguna: {axiosErrorMessage(usersQuery.error)}
        </p>
      )}
      {usersQuery.isSuccess && users.length === 0 && (
        <p className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
          Tidak ada pengguna yang cocok dengan filter.
        </p>
      )}

      <div className="grid gap-2">
        {users.map((user) => (
          <UserRow
            key={user.id}
            user={user}
            editable={canManage && user.id !== actor.id}
            busy={status.isPending}
            onEditRole={() => setEditing(user)}
            onViewLog={canViewLog ? () => onViewLog(user.id) : undefined}
            onEnable={() => setDisabled(user, false)}
            onDisable={() => setDisabling(user)}
          />
        ))}
      </div>

      {total > limit && (
        <footer className="flex items-center justify-between gap-3 border-t pt-4 text-sm">
          <p className="text-muted-foreground tabular-nums">
            Halaman {page} dari {Math.ceil(total / limit)} ({total} pengguna)
          </p>
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={page <= 1 || usersQuery.isFetching}
              onClick={() => applyFilter({ page: page - 1 })}
            >
              <ChevronLeft />
              Sebelumnya
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={page * limit >= total || usersQuery.isFetching}
              onClick={() => applyFilter({ page: page + 1 })}
            >
              Berikutnya
              <ChevronRight />
            </Button>
          </div>
        </footer>
      )}

      {creating && (
        <UserCreateDialog roles={roles} actor={actor} onClose={() => setCreating(false)} />
      )}
      {editing && (
        <UserRoleDialog
          user={editing}
          roles={roles}
          actor={actor}
          onClose={() => setEditing(undefined)}
        />
      )}
      <SimpleAlertDialog
        open={disabling !== undefined}
        onOpenChange={(open) => !open && setDisabling(undefined)}
        title={`Nonaktifkan ${disabling?.name ?? 'pengguna'}?`}
        description="Semua sesi masuknya langsung dicabut dan ia tidak dapat masuk sampai diaktifkan kembali."
        cancelText="Batal"
        confirmText="Nonaktifkan"
        onConfirm={() => disabling && setDisabled(disabling, true)}
      />
    </section>
  )
}

function UserRow({
  user,
  editable,
  busy,
  onEditRole,
  onViewLog,
  onEnable,
  onDisable,
}: {
  user: AccessUser
  editable: boolean
  busy: boolean
  onEditRole: () => void
  onViewLog?: () => void
  onEnable: () => void
  onDisable: () => void
}) {
  const disabled = user.disabled_at !== null
  return (
    <article className="flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-card p-4 text-sm shadow-xs">
      <div className="flex min-w-0 items-center gap-3">
        <Avatar className="size-9">
          {user.image && <AvatarImage src={user.image} alt={user.name} />}
          <AvatarFallback>{initials(user.name)}</AvatarFallback>
        </Avatar>
        <div className="grid min-w-0 gap-0.5">
          <span className="truncate font-medium">{user.name}</span>
          <span className="truncate text-xs text-muted-foreground">{user.email}</span>
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <Badge variant="primary" appearance="light" size="sm">
          {user.role_name}
        </Badge>
        <Badge variant={disabled ? 'destructive' : 'success'} appearance="light" size="sm">
          {disabled ? 'Nonaktif' : 'Aktif'}
        </Badge>
        <span className="text-xs text-muted-foreground tabular-nums">
          {user.event_assignments} penugasan acara
        </span>
        {editable && (
          <Button variant="outline" size="sm" onClick={onEditRole}>
            Ubah peran
          </Button>
        )}
        {(editable || onViewLog) && (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" size="sm" aria-label={`Aksi lain untuk ${user.name}`}>
                <MoreHorizontal />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="min-w-44">
              {onViewLog && (
                <DropdownMenuItem onClick={onViewLog}>Lihat log audit</DropdownMenuItem>
              )}
              {editable && onViewLog && <DropdownMenuSeparator />}
              {editable && disabled && (
                <DropdownMenuItem disabled={busy} onClick={onEnable}>
                  Aktifkan
                </DropdownMenuItem>
              )}
              {editable && !disabled && (
                <DropdownMenuItem variant="destructive" disabled={busy} onClick={onDisable}>
                  Nonaktifkan
                </DropdownMenuItem>
              )}
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </div>
    </article>
  )
}
