import { useMutation } from '@tanstack/react-query'
import { Eye, EyeOff } from 'lucide-react'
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
import { Input, InputWrapper } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { AccessRole } from '@/lib/api/models/access'
import { accessQueries } from '@/lib/api/queries/access'

import { assignableRoles } from './rules'
import type { AccessActor } from './use-access-actor'

// Same bounds as the email-password sign-in; the server checks them again.
const MIN_PASSWORD = 8
const MAX_PASSWORD = 128

export function UserCreateDialog({
  roles,
  actor,
  onClose,
}: {
  roles: AccessRole[]
  actor: AccessActor
  onClose: () => void
}) {
  const [showPassword, setShowPassword] = useState(false)
  const mutation = useMutation(accessQueries.createUser)
  const options = assignableRoles(roles, actor)
  const pending = mutation.isPending

  const form = useTextForm({ name: '', email: '', password: '', role_id: '' }, (values) => {
    if (!values.role_id) {
      toast.error('Pilih peran pengguna.')
      return
    }
    const name = values.name.trim()
    mutation.mutate(
      { ...values, name, email: values.email.trim() },
      {
        onSuccess: () => {
          toast.success(`${name} ditambahkan. Bagikan password sementaranya secara pribadi.`)
          onClose()
        },
        onError: (error) => toast.error(axiosErrorMessage(error)),
      },
    )
  })

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Tambah pengguna</DialogTitle>
          <DialogDescription>
            Akun langsung aktif. Minta pengguna mengganti password sementara setelah masuk.
          </DialogDescription>
        </DialogHeader>
        <form id="user-create-form" onSubmit={form.onSubmit} className="grid gap-4">
          <div className="grid gap-1.5">
            <Label htmlFor="user-create-name">Nama</Label>
            <Input
              id="user-create-name"
              required
              maxLength={100}
              autoComplete="off"
              disabled={pending}
              {...form.field('name')}
            />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="user-create-email">Email</Label>
            <Input
              id="user-create-email"
              type="email"
              required
              maxLength={254}
              autoComplete="off"
              disabled={pending}
              {...form.field('email')}
            />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="user-create-password">Password sementara</Label>
            <InputWrapper>
              <Input
                id="user-create-password"
                type={showPassword ? 'text' : 'password'}
                required
                minLength={MIN_PASSWORD}
                maxLength={MAX_PASSWORD}
                autoComplete="new-password"
                disabled={pending}
                {...form.field('password')}
              />
              <Button
                type="button"
                variant="ghost"
                size="xs"
                aria-label={showPassword ? 'Sembunyikan password' : 'Lihat password'}
                aria-pressed={showPassword}
                onClick={() => setShowPassword((visible) => !visible)}
              >
                {showPassword ? <EyeOff /> : <Eye />}
              </Button>
            </InputWrapper>
            <p className="text-xs text-muted-foreground">Minimal {MIN_PASSWORD} karakter.</p>
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="user-create-role">Peran</Label>
            <Select
              value={form.values.role_id}
              onValueChange={(value) => form.setValue('role_id', value)}
              disabled={pending}
            >
              <SelectTrigger id="user-create-role" size="lg">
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
        </form>
        <DialogFooter>
          <Button variant="outline" onClick={onClose} disabled={pending}>
            Batal
          </Button>
          <Button type="submit" form="user-create-form" disabled={pending}>
            Tambah
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
