import { useMutation } from '@tanstack/react-query'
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
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { AccessRole } from '@/lib/api/models/access'
import { accessQueries } from '@/lib/api/queries/access'

/** create: blank role; duplicate: copy of `role`; rename: edit name of `role`. */
export type RoleFormMode =
  | { kind: 'create' }
  | { kind: 'duplicate'; role: AccessRole }
  | { kind: 'rename'; role: AccessRole }

const NONE = '__none__'
// Same rule as the roles.key CHECK constraint (migration 000033).
const KEY_PATTERN = '[a-z][a-z0-9_]{1,39}'

const TITLES: Record<RoleFormMode['kind'], string> = {
  create: 'Tambah peran',
  duplicate: 'Duplikat peran',
  rename: 'Ganti nama peran',
}

function defaults(mode: RoleFormMode) {
  if (mode.kind === 'create') return { key: '', name: '', description: '', copy_from: NONE }
  const { role } = mode
  if (mode.kind === 'rename') {
    return { key: role.key, name: role.name, description: role.description, copy_from: NONE }
  }
  return {
    key: `${role.key}_salinan`.slice(0, 40),
    name: `${role.name} (Salinan)`,
    description: role.description,
    copy_from: role.id,
  }
}

export function RoleFormDialog({
  mode,
  roles,
  onClose,
}: {
  mode: RoleFormMode
  roles: AccessRole[]
  onClose: () => void
}) {
  const create = useMutation(accessQueries.createRole)
  const rename = useMutation(accessQueries.renameRole)
  const pending = create.isPending || rename.isPending
  const isRename = mode.kind === 'rename'

  const callbacks = {
    onSuccess: () => {
      toast.success(isRename ? 'Nama peran diperbarui.' : 'Peran ditambahkan.')
      onClose()
    },
    onError: (error: unknown) => toast.error(axiosErrorMessage(error)),
  }

  const form = useTextForm(defaults(mode), (values) => {
    const name = values.name.trim()
    const description = values.description.trim()
    if (mode.kind === 'rename') {
      rename.mutate({ id: mode.role.id, name, description }, callbacks)
      return
    }
    // The API takes the initial matrix itself, so copy the source role's list.
    const permissions = roles.find((role) => role.id === values.copy_from)?.permissions
    create.mutate({ key: values.key, name, description, permissions }, callbacks)
  })

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{TITLES[mode.kind]}</DialogTitle>
          <DialogDescription>
            {isRename
              ? 'Kunci peran tidak dapat diubah setelah dibuat.'
              : 'Atur izinnya pada matriks setelah peran dibuat.'}
          </DialogDescription>
        </DialogHeader>
        <form id="role-form" onSubmit={form.onSubmit} className="grid gap-4">
          <div className="grid gap-1.5">
            <Label htmlFor="role-name">Nama</Label>
            <Input
              id="role-name"
              required
              maxLength={80}
              disabled={pending}
              {...form.field('name')}
            />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="role-key">Kunci</Label>
            <Input
              id="role-key"
              required
              pattern={KEY_PATTERN}
              title="Huruf kecil, angka atau garis bawah; diawali huruf; 2–40 karakter."
              disabled={pending || isRename}
              {...form.field('key')}
            />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="role-description">Deskripsi</Label>
            <Textarea
              id="role-description"
              maxLength={500}
              rows={3}
              disabled={pending}
              {...form.field('description')}
            />
          </div>
          {!isRename && (
            <div className="grid gap-1.5">
              <Label htmlFor="role-copy">Salin izin dari</Label>
              <Select
                value={form.values.copy_from}
                onValueChange={(value) => form.setValue('copy_from', value)}
                disabled={pending}
              >
                <SelectTrigger id="role-copy" size="lg">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={NONE}>Mulai tanpa izin</SelectItem>
                  {roles
                    .filter((role) => !role.is_superuser)
                    .map((role) => (
                      <SelectItem key={role.id} value={role.id}>
                        {role.name}
                      </SelectItem>
                    ))}
                </SelectContent>
              </Select>
            </div>
          )}
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={onClose} disabled={pending}>
            Batal
          </Button>
          <Button type="submit" form="role-form" disabled={pending}>
            Simpan
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
