import { useMutation } from '@tanstack/react-query'
import { Lock } from 'lucide-react'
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
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardHeader,
  CardHeading,
  CardTitle,
  CardToolbar,
} from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { AccessRole, Permission, PermissionGroup } from '@/lib/api/models/access'
import { accessQueries } from '@/lib/api/queries/access'

import { moduleLabel } from './labels'
import type { AccessActor } from './use-access-actor'

/** Why the matrix of `role` is read-only for `actor`, or '' when it is editable. */
function lockReason(role: AccessRole, actor: AccessActor) {
  if (role.is_superuser) {
    return 'Peran super user melewati semua pemeriksaan izin, sehingga matriksnya tidak dapat diubah.'
  }
  if (!actor.can('roles.manage')) return 'Anda tidak memiliki izin Kelola peran.'
  if (role.is_system && !actor.isSuperuser) {
    return 'Hanya super user yang dapat mengubah izin peran sistem.'
  }
  return ''
}

/**
 * Permission switches of one role, grouped by module. Changes stay local until
 * the admin confirms the diff; the parent remounts it per role version.
 */
export function PermissionMatrix({
  role,
  groups,
  actor,
}: {
  role: AccessRole
  groups: PermissionGroup[]
  actor: AccessActor
}) {
  const [draft, setDraft] = useState(() => new Set(role.permissions))
  const [confirming, setConfirming] = useState(false)
  const mutation = useMutation(accessQueries.setRolePermissions)

  const reason = lockReason(role, actor)
  const original = new Set(role.permissions)
  const catalog = groups.flatMap((group) => group.permissions)
  const added = catalog.filter((perm) => draft.has(perm.key) && !original.has(perm.key))
  const removed = catalog.filter((perm) => !draft.has(perm.key) && original.has(perm.key))
  const dirty = added.length + removed.length > 0
  // Anti-escalation (plan §2.4): only permissions the actor holds can be toggled.
  const editable = (perm: Permission) =>
    !reason && (actor.isSuperuser || actor.permissions.has(perm.key))
  const allOn = (perms: Permission[]) => perms.every((perm) => draft.has(perm.key))

  function toggle(perms: Permission[], on: boolean) {
    setDraft((current) => {
      const next = new Set(current)
      for (const perm of perms.filter(editable)) {
        if (on) next.add(perm.key)
        else next.delete(perm.key)
      }
      return next
    })
  }

  function save() {
    mutation.mutate(
      { id: role.id, permissions: [...draft] },
      {
        onSuccess: () => toast.success(`Izin ${role.name} disimpan.`),
        onError: (error) => toast.error(axiosErrorMessage(error)),
        onSettled: () => setConfirming(false),
      },
    )
  }

  return (
    <section className="grid gap-4" aria-label={`Matriks izin ${role.name}`}>
      <header className="flex flex-wrap items-center justify-between gap-3">
        <div className="grid gap-0.5">
          <h2 className="text-lg font-semibold">{role.name}</h2>
          <p className="text-xs text-muted-foreground">
            {role.is_superuser ? 'Semua izin' : `${draft.size} dari ${catalog.length} izin aktif`}
          </p>
        </div>
        {!reason && (
          <div className="flex flex-wrap items-center gap-3">
            <div className="flex items-center gap-2">
              <Switch
                id="perm-all"
                checked={allOn(catalog)}
                onCheckedChange={(on) => toggle(catalog, on)}
              />
              <Label htmlFor="perm-all">Pilih semua modul</Label>
            </div>
            <Button
              variant="outline"
              disabled={!dirty || mutation.isPending}
              onClick={() => setDraft(new Set(role.permissions))}
            >
              Batalkan
            </Button>
            <Button disabled={!dirty || mutation.isPending} onClick={() => setConfirming(true)}>
              Simpan perubahan
            </Button>
          </div>
        )}
      </header>

      {reason && (
        <p className="flex items-start gap-2 rounded-xl border border-dashed p-3 text-sm text-muted-foreground">
          <Lock className="mt-0.5 size-4 shrink-0" aria-hidden />
          {reason}
        </p>
      )}

      <div className="grid gap-3 xl:grid-cols-2">
        {groups.map((group) => (
          <Card key={group.module}>
            <CardHeader>
              <CardHeading>
                <CardTitle>{moduleLabel(group.module)}</CardTitle>
              </CardHeading>
              {!reason && (
                <CardToolbar>
                  <Switch
                    aria-label={`Semua izin ${moduleLabel(group.module)}`}
                    checked={allOn(group.permissions)}
                    onCheckedChange={(on) => toggle(group.permissions, on)}
                  />
                </CardToolbar>
              )}
            </CardHeader>
            <CardContent className="grid gap-3">
              {group.permissions.map((perm) => (
                <div key={perm.key} className="flex items-start justify-between gap-3">
                  <Label htmlFor={`perm-${perm.key}`} className="grid gap-0.5 font-normal">
                    <span className="font-medium">{perm.label}</span>
                    <span className="text-xs text-muted-foreground">{perm.description}</span>
                  </Label>
                  <Switch
                    id={`perm-${perm.key}`}
                    checked={role.is_superuser || draft.has(perm.key)}
                    disabled={!editable(perm)}
                    onCheckedChange={(on) => toggle([perm], on)}
                  />
                </div>
              ))}
            </CardContent>
          </Card>
        ))}
      </div>

      <AlertDialog open={confirming} onOpenChange={setConfirming}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Simpan izin {role.name}?</AlertDialogTitle>
            <AlertDialogDescription>
              Berlaku untuk {role.user_count} pengguna paling lambat 30 detik.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <DiffList
            title="Ditambahkan"
            perms={added}
            className="text-green-700 dark:text-green-500"
          />
          <DiffList title="Dicabut" perms={removed} className="text-destructive" />
          <AlertDialogFooter>
            <AlertDialogCancel disabled={mutation.isPending}>Batal</AlertDialogCancel>
            <AlertDialogAction
              disabled={mutation.isPending}
              onClick={(event) => {
                event.preventDefault() // Keep the dialog open until the save settles.
                save()
              }}
            >
              Simpan
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </section>
  )
}

function DiffList({
  title,
  perms,
  className,
}: {
  title: string
  perms: Permission[]
  className: string
}) {
  if (perms.length === 0) return null
  return (
    <div className="grid gap-1 text-sm">
      <p className={`font-medium ${className}`}>
        {title} ({perms.length})
      </p>
      <ul className="list-inside list-disc text-muted-foreground">
        {perms.map((perm) => (
          <li key={perm.key}>
            {moduleLabel(perm.module)}: {perm.label}
          </li>
        ))}
      </ul>
    </div>
  )
}
