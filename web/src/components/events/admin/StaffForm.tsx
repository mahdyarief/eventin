import { useMutation, useQuery } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventStaffAssignment } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

const ALL_SESSIONS = '__all__'

export default function StaffForm({ eventId, onDone }: { eventId: string; onDone: () => void }) {
  const assign = useMutation(adminEventQueries.assign(eventId))
  const sessions = useQuery(adminEventQueries.sessions(eventId))
  const staff = useQuery(adminEventQueries.staff(eventId))
  const sessionList = sessions.data ?? []
  const staffList = staff.data ?? []
  const [formOpen, setFormOpen] = useState(false)
  const [editingEmail, setEditingEmail] = useState<string | null>(null)

  const form = useTextForm(
    { email: '', role: 'staff', assigned_gate: '', assigned_session_id: '' },
    (values) => {
      const email = values.email.trim()
      const role = values.role === 'manager' ? 'manager' : 'staff'
      const assigned_gate = values.assigned_gate.trim()
      const assigned_session_id = values.assigned_session_id.trim()
      assign.mutate(
        {
          email,
          role,
          assigned_gate,
          assigned_session_id: assigned_session_id || undefined,
        },
        {
          onSuccess: () => {
            toast.success(`Akses untuk ${email} disimpan`)
            setFormOpen(false)
            setEditingEmail(null)
            onDone()
          },
        },
      )
    },
  )

  function openAdd() {
    assign.reset()
    setEditingEmail(null)
    form.setValue('email', '')
    form.setValue('role', 'staff')
    form.setValue('assigned_gate', '')
    form.setValue('assigned_session_id', '')
    setFormOpen(true)
  }

  function editAssignment(item: EventStaffAssignment) {
    assign.reset()
    setEditingEmail(item.email)
    form.setValue('email', item.email)
    form.setValue('role', item.role)
    form.setValue('assigned_gate', item.assigned_gate)
    form.setValue('assigned_session_id', item.assigned_session_id ?? '')
    setFormOpen(true)
  }

  return (
    <div className="grid gap-5 px-5 pb-6">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="font-semibold">Daftar panitia saat ini ({staffList.length})</h3>
        <Button type="button" size="sm" onClick={openAdd}>
          <Plus />
          Tambah panitia
        </Button>
      </div>

      <section className="grid gap-3">
        {staff.isPending && <p className="text-sm text-muted-foreground">Memuat panitia…</p>}
        {staff.error && (
          <p className="text-sm text-destructive" role="alert">
            {axiosErrorMessage(staff.error)}
          </p>
        )}
        {!staff.isPending && !staff.error && staffList.length === 0 && (
          <p className="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground">
            Belum ada panitia yang ditetapkan.
          </p>
        )}
        {staffList.length > 0 && (
          <ul className="grid gap-2">
            {staffList.map((item) => (
              <li
                key={item.user_id}
                className="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-3 text-sm"
              >
                <div className="grid min-w-0 gap-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="truncate font-medium">{item.email}</span>
                    <Badge variant={item.role === 'manager' ? 'primary' : 'secondary'}>
                      {item.role === 'manager' ? 'Pengelola' : 'Petugas'}
                    </Badge>
                  </div>
                  <p className="text-xs text-muted-foreground">
                    Gerbang: {item.assigned_gate || 'Semua gerbang'}
                    {' · '}
                    Sesi: {item.assigned_session_title || 'Semua sesi'}
                  </p>
                </div>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={() => editAssignment(item)}
                >
                  Ubah
                </Button>
              </li>
            ))}
          </ul>
        )}
      </section>

      <Dialog
        open={formOpen}
        onOpenChange={(open) => {
          if (!open && !assign.isPending) setFormOpen(false)
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{editingEmail ? 'Ubah akses panitia' : 'Tambah panitia'}</DialogTitle>
            <DialogDescription>
              Tetapkan hak akses, gerbang tugas, dan sesi untuk akun panitia acara ini.
            </DialogDescription>
          </DialogHeader>
          <form className="grid gap-4" onSubmit={form.onSubmit}>
            <label className="grid gap-2 text-sm font-medium">
              Email akun panitia
              <Input
                {...form.field('email')}
                type="email"
                required
                placeholder="petugas@example.com"
              />
            </label>
            <fieldset className="grid gap-2.5 text-sm">
              <legend className="mb-1.5 font-medium">Hak akses untuk acara ini</legend>
              <label className="flex items-center gap-3 rounded-lg border p-3">
                <input
                  type="radio"
                  {...form.field('role')}
                  value="staff"
                  checked={form.values.role === 'staff'}
                />
                <span>
                  <strong>Petugas</strong>
                  <br />
                  <span className="text-xs text-muted-foreground">
                    Periksa tiket dan pantau kehadiran.
                  </span>
                </span>
              </label>
              <label className="flex items-center gap-3 rounded-lg border p-3">
                <input
                  type="radio"
                  {...form.field('role')}
                  value="manager"
                  checked={form.values.role === 'manager'}
                />
                <span>
                  <strong>Pengelola</strong>
                  <br />
                  <span className="text-xs text-muted-foreground">
                    Ubah acara, kelola panitia, dan unduh data peserta.
                  </span>
                </span>
              </label>
            </fieldset>
            <label className="grid gap-2 text-sm font-medium">
              Gerbang tugas (opsional)
              <Input
                {...form.field('assigned_gate')}
                placeholder="Kosongkan jika boleh di semua gerbang"
              />
            </label>
            {sessionList.length > 0 && (
              <label className="grid gap-2 text-sm font-medium">
                Sesi tugas (opsional)
                <Select
                  value={form.values.assigned_session_id || ALL_SESSIONS}
                  onValueChange={(value) =>
                    form.setValue('assigned_session_id', value === ALL_SESSIONS ? '' : value)
                  }
                >
                  <SelectTrigger size="lg" className="font-normal">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={ALL_SESSIONS}>Semua sesi</SelectItem>
                    {sessionList.map((s) => (
                      <SelectItem key={s.id} value={s.id}>
                        {s.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </label>
            )}
            {assign.error && (
              <p className="text-sm text-destructive" role="alert">
                {axiosErrorMessage(assign.error)}
              </p>
            )}
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                disabled={assign.isPending}
                onClick={() => setFormOpen(false)}
              >
                Batal
              </Button>
              <Button type="submit" disabled={assign.isPending}>
                {assign.isPending ? 'Menyimpan…' : 'Simpan akses'}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  )
}
