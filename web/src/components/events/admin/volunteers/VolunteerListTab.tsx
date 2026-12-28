import { useMutation, useQuery } from '@tanstack/react-query'
import { Pencil, Plus, RefreshCw, Trash2, UsersRound } from 'lucide-react'
import { useState, type FormEvent } from 'react'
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { EventVolunteer, VolunteerInput, VolunteerStatus } from '@/lib/api/models/volunteer'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

const statusMeta: Record<VolunteerStatus, { label: string; cls: string }> = {
  active: {
    label: 'Aktif',
    cls: 'bg-teal-100 text-teal-900 dark:bg-teal-950/60 dark:text-teal-200',
  },
  standby: {
    label: 'Siaga',
    cls: 'bg-amber-100 text-amber-900 dark:bg-amber-950/60 dark:text-amber-200',
  },
  inactive: { label: 'Nonaktif', cls: 'bg-muted text-muted-foreground' },
}

const roleSuggestions = [
  'Koordinator',
  'Registrasi',
  'Konsumsi',
  'Keamanan',
  'Parkir',
  'Media & Dokumentasi',
  'Perlengkapan',
  'Kebersihan',
]

const emptyForm: VolunteerInput = {
  name: '',
  phone: '',
  email: '',
  role: '',
  status: 'active',
  notes: '',
}

export function VolunteerListTab({ event }: { event: ManagedEvent }) {
  const list = useQuery(adminEventQueries.volunteers(event.id))
  const create = useMutation(adminEventQueries.createVolunteer(event.id))
  const update = useMutation(adminEventQueries.updateVolunteer(event.id))
  const remove = useMutation(adminEventQueries.deleteVolunteer(event.id))

  const [formOpen, setFormOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [form, setForm] = useState<VolunteerInput>(emptyForm)

  const volunteers = list.data ?? []
  const saving = create.isPending || update.isPending
  const idleSubmitLabel = editingId ? 'Simpan perubahan' : 'Tambah relawan'
  const submitLabel = saving ? 'Menyimpan…' : idleSubmitLabel

  function resetForm() {
    setFormOpen(false)
    setEditingId(null)
    setForm(emptyForm)
  }

  function openAdd() {
    setEditingId(null)
    setForm(emptyForm)
    setFormOpen(true)
  }

  function startEdit(item: EventVolunteer) {
    setEditingId(item.id)
    setForm({
      name: item.name,
      phone: item.phone,
      email: item.email,
      role: item.role,
      status: item.status,
      notes: item.notes,
    })
    setFormOpen(true)
  }

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    const payload: VolunteerInput = {
      name: form.name.trim(),
      phone: form.phone.trim(),
      email: form.email.trim(),
      role: form.role.trim(),
      status: form.status,
      notes: form.notes.trim(),
    }
    if (!payload.name || !payload.role) {
      toast.error('Nama dan peran relawan wajib diisi.')
      return
    }
    if (editingId) {
      update.mutate(
        { volunteerId: editingId, body: payload },
        {
          onSuccess: () => {
            resetForm()
            toast.success('Data relawan diperbarui')
          },
          onError: (err) => toast.error(axiosErrorMessage(err)),
        },
      )
      return
    }
    create.mutate(payload, {
      onSuccess: () => {
        resetForm()
        toast.success('Relawan ditambahkan')
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  function handleDelete(item: EventVolunteer) {
    remove.mutate(item.id, {
      onSuccess: () => {
        if (editingId === item.id) resetForm()
        toast.success(`Relawan ${item.name} dihapus`)
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm text-muted-foreground">
          Total: <strong>{volunteers.length}</strong> relawan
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
          <Button size="sm" onClick={openAdd}>
            <Plus />
            Tambah relawan
          </Button>
        </div>
      </div>

      <Dialog
        open={formOpen}
        onOpenChange={(open) => {
          if (!open && !saving) resetForm()
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <UsersRound className="size-4" />
              {editingId ? 'Ubah data relawan' : 'Tambah relawan baru'}
            </DialogTitle>
            <DialogDescription>
              Lengkapi identitas, peran, dan kontak relawan acara ini.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleSubmit} className="grid gap-4">
            <div className="grid gap-3 sm:grid-cols-2">
              <label className="grid gap-1 text-xs font-medium">
                Nama lengkap *
                <Input
                  required
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                  placeholder="Mis. Ahmad Fauzi"
                  maxLength={150}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Peran / divisi *
                <Input
                  required
                  list="volunteer-role-suggestions"
                  value={form.role}
                  onChange={(e) => setForm({ ...form, role: e.target.value })}
                  placeholder="Mis. Registrasi"
                  maxLength={100}
                />
                <datalist id="volunteer-role-suggestions">
                  {roleSuggestions.map((role) => (
                    <option key={role} value={role} />
                  ))}
                </datalist>
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Nomor WhatsApp / HP
                <Input
                  value={form.phone}
                  onChange={(e) => setForm({ ...form, phone: e.target.value })}
                  placeholder="08xxxxxxxxxx"
                  maxLength={40}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Email (opsional)
                <Input
                  type="email"
                  value={form.email}
                  onChange={(e) => setForm({ ...form, email: e.target.value })}
                  placeholder="relawan@contoh.id"
                  maxLength={200}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Status
                <Select
                  value={form.status}
                  onValueChange={(value) => setForm({ ...form, status: value as VolunteerStatus })}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="active">Aktif</SelectItem>
                    <SelectItem value="standby">Siaga</SelectItem>
                    <SelectItem value="inactive">Nonaktif</SelectItem>
                  </SelectContent>
                </Select>
              </label>
              <label className="grid gap-1 text-xs font-medium sm:col-span-2">
                Catatan tugas (opsional)
                <Textarea
                  rows={2}
                  value={form.notes}
                  onChange={(e) => setForm({ ...form, notes: e.target.value })}
                  placeholder="Mis. Bertanggung jawab di pintu ikhwan"
                  maxLength={500}
                />
              </label>
            </div>
            <DialogFooter>
              <Button type="button" variant="outline" disabled={saving} onClick={resetForm}>
                Batal
              </Button>
              <Button type="submit" disabled={saving}>
                <Plus />
                {submitLabel}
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
          Memuat daftar relawan…
        </p>
      )}
      {!list.error && !list.isPending && volunteers.length === 0 && (
        <p className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
          Belum ada relawan terdaftar untuk acara ini.
        </p>
      )}

      {volunteers.length > 0 && (
        <div className="overflow-x-auto rounded-xl border">
          <table className="w-full text-left text-sm">
            <thead className="border-b bg-muted/40 text-xs text-muted-foreground">
              <tr>
                <th className="px-3 py-2.5">Nama & Kontak</th>
                <th className="px-3 py-2.5">Peran</th>
                <th className="px-3 py-2.5">Giliran</th>
                <th className="px-3 py-2.5">Status</th>
                <th className="px-3 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {volunteers.map((item) => {
                const meta = statusMeta[item.status]
                return (
                  <tr key={item.id}>
                    <td className="px-3 py-2.5">
                      <div className="font-medium wrap-anywhere">{item.name}</div>
                      {(item.phone || item.email) && (
                        <div className="text-xs text-muted-foreground wrap-anywhere">
                          {[item.phone, item.email].filter(Boolean).join(' · ')}
                        </div>
                      )}
                      {item.notes && (
                        <div className="mt-0.5 text-xs text-muted-foreground wrap-anywhere">
                          {item.notes}
                        </div>
                      )}
                    </td>
                    <td className="px-3 py-2.5 text-xs">{item.role}</td>
                    <td className="px-3 py-2.5 text-xs tabular-nums">{item.shift_count}</td>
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
                          aria-label={`Ubah ${item.name}`}
                          onClick={() => startEdit(item)}
                        >
                          <Pencil />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-destructive hover:text-destructive"
                          aria-label={`Hapus ${item.name}`}
                          disabled={remove.isPending}
                          onClick={() => handleDelete(item)}
                        >
                          <Trash2 />
                        </Button>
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
