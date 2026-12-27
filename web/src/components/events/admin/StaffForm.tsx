import { useMutation } from '@tanstack/react-query'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

export default function StaffForm({ eventId, onDone }: { eventId: string; onDone: () => void }) {
  const assign = useMutation(adminEventQueries.assign(eventId))
  const form = useTextForm({ email: '', role: 'staff' }, (values) => {
    const email = values.email.trim()
    const role = values.role === 'manager' ? 'manager' : 'staff'
    assign.mutate(
      { email, role },
      {
        onSuccess: () => {
          toast.success(`Akses untuk ${email} disimpan`)
          onDone()
        },
      },
    )
  })
  return (
    <form className="grid gap-4 px-5 pb-6" onSubmit={form.onSubmit}>
      <label className="grid gap-2 font-medium">
        Email akun panitia
        <Input {...form.field('email')} type="email" required placeholder="petugas@example.com" />
      </label>
      <fieldset className="grid gap-3">
        <legend className="mb-2 font-medium">Hak akses untuk acara ini</legend>
        <label className="flex items-center gap-3 rounded-lg border p-4">
          <input
            type="radio"
            {...form.field('role')}
            value="staff"
            checked={form.values.role === 'staff'}
          />
          <span>
            <strong>Petugas</strong>
            <br />
            Periksa tiket dan pantau kehadiran.
          </span>
        </label>
        <label className="flex items-center gap-3 rounded-lg border p-4">
          <input
            type="radio"
            {...form.field('role')}
            value="manager"
            checked={form.values.role === 'manager'}
          />
          <span>
            <strong>Pengelola</strong>
            <br />
            Ubah acara, kelola panitia, dan unduh data peserta.
          </span>
        </label>
      </fieldset>
      {assign.error && (
        <p className="text-destructive" role="alert">
          {axiosErrorMessage(assign.error)}
        </p>
      )}
      <Button type="submit" disabled={assign.isPending}>
        {assign.isPending ? 'Menyimpan…' : 'Simpan akses'}
      </Button>
    </form>
  )
}
