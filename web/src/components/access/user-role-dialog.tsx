import { useMutation } from '@tanstack/react-query'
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
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { AccessRole, AccessUser } from '@/lib/api/models/access'
import { accessQueries } from '@/lib/api/queries/access'

import { assignableRoles } from './rules'
import type { AccessActor } from './use-access-actor'

export function UserRoleDialog({
  user,
  roles,
  actor,
  onClose,
}: {
  user: AccessUser
  roles: AccessRole[]
  actor: AccessActor
  onClose: () => void
}) {
  const [roleId, setRoleId] = useState(user.role_id)
  const mutation = useMutation(accessQueries.updateUser)
  const options = assignableRoles(roles, actor)

  function save() {
    mutation.mutate(
      { id: user.id, role_id: roleId },
      {
        onSuccess: () => {
          toast.success(`Peran ${user.name} diperbarui.`)
          onClose()
        },
        onError: (error) => toast.error(axiosErrorMessage(error)),
      },
    )
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Ubah peran</DialogTitle>
          <DialogDescription>
            {user.name} ({user.email}). Perubahan berlaku paling lambat 30 detik.
          </DialogDescription>
        </DialogHeader>
        <div className="grid gap-1.5">
          <Label htmlFor="user-role">Peran</Label>
          <Select value={roleId} onValueChange={setRoleId} disabled={mutation.isPending}>
            <SelectTrigger id="user-role" size="lg">
              <SelectValue placeholder="Pilih peran" />
            </SelectTrigger>
            <SelectContent>
              {options.map((role) => (
                <SelectItem key={role.id} value={role.id}>
                  {role.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <p className="text-xs text-muted-foreground">
            Hanya peran yang izinnya Anda miliki yang dapat diberikan.
          </p>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={onClose} disabled={mutation.isPending}>
            Batal
          </Button>
          <Button onClick={save} disabled={mutation.isPending || roleId === user.role_id}>
            Simpan
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
