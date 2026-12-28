import { useMutation, useQuery } from '@tanstack/react-query'
import { CalendarClock, Pencil, Plus, RefreshCw, Trash2 } from 'lucide-react'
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
import type { EventVolunteerShift, VolunteerShiftInput } from '@/lib/api/models/volunteer'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

const ALL_SESSIONS = '__all__'

const zoneOffsets: Record<string, string> = {
  'Asia/Jakarta': '+07:00',
  'Asia/Makassar': '+08:00',
  'Asia/Jayapura': '+09:00',
  UTC: '+00:00',
}

function toLocalDateTime(iso: string, timezone: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat('sv-SE', {
    timeZone: zoneOffsets[timezone] ? timezone : 'UTC',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
    .format(date)
    .replace(' ', 'T')
}

function toIsoDateTime(localValue: string, timezone: string): string {
  const offset = zoneOffsets[timezone] ?? '+00:00'
  return new Date(`${localValue}:00${offset}`).toISOString()
}

function formatShiftRange(startIso: string, endIso: string, timezone: string) {
  const tz = zoneOffsets[timezone] ? timezone : 'UTC'
  const start = new Date(startIso)
  const end = new Date(endIso)
  const datePart = start.toLocaleDateString('id-ID', {
    timeZone: tz,
    day: '2-digit',
    month: 'short',
    year: 'numeric',
  })
  const startTime = start.toLocaleTimeString('id-ID', {
    timeZone: tz,
    hour: '2-digit',
    minute: '2-digit',
  })
  const endTime = end.toLocaleTimeString('id-ID', {
    timeZone: tz,
    hour: '2-digit',
    minute: '2-digit',
  })
  return { datePart, timeRange: `${startTime} – ${endTime}` }
}

export function VolunteerShiftTab({ event }: { event: ManagedEvent }) {
  const volunteersQuery = useQuery(adminEventQueries.volunteers(event.id))
  const sessionsQuery = useQuery(adminEventQueries.sessions(event.id))
  const shiftsQuery = useQuery(adminEventQueries.volunteerShifts(event.id))
  const create = useMutation(adminEventQueries.createVolunteerShift(event.id))
  const update = useMutation(adminEventQueries.updateVolunteerShift(event.id))
  const remove = useMutation(adminEventQueries.deleteVolunteerShift(event.id))

  const defaultStart = toLocalDateTime(event.starts_at, event.timezone)
  const defaultEnd = toLocalDateTime(
    new Date(Date.parse(event.starts_at) + 60 * 60 * 1000).toISOString(),
    event.timezone,
  )

  const [formOpen, setFormOpen] = useState(false)
  const [editingId, setEditingId] = useState<string | null>(null)
  const [volunteerId, setVolunteerId] = useState('')
  const [sessionId, setSessionId] = useState('')
  const [task, setTask] = useState('')
  const [location, setLocation] = useState(event.location)
  const [startsAt, setStartsAt] = useState(defaultStart)
  const [endsAt, setEndsAt] = useState(defaultEnd)
  const [notes, setNotes] = useState('')

  const volunteers = volunteersQuery.data ?? []
  const sessions = sessionsQuery.data ?? []
  const shifts = shiftsQuery.data ?? []
  const saving = create.isPending || update.isPending
  const idleSubmitLabel = editingId ? 'Simpan perubahan' : 'Tambah jadwal'
  const submitLabel = saving ? 'Menyimpan…' : idleSubmitLabel

  function resetForm() {
    setFormOpen(false)
    setEditingId(null)
    setVolunteerId('')
    setSessionId('')
    setTask('')
    setLocation(event.location)
    setStartsAt(defaultStart)
    setEndsAt(defaultEnd)
    setNotes('')
  }

  function openAdd() {
    setEditingId(null)
    setVolunteerId('')
    setSessionId('')
    setTask('')
    setLocation(event.location)
    setStartsAt(defaultStart)
    setEndsAt(defaultEnd)
    setNotes('')
    setFormOpen(true)
  }

  function startEdit(shift: EventVolunteerShift) {
    setEditingId(shift.id)
    setVolunteerId(shift.volunteer_id)
    setSessionId(shift.session_id ?? '')
    setTask(shift.task)
    setLocation(shift.location)
    setStartsAt(toLocalDateTime(shift.starts_at, event.timezone))
    setEndsAt(toLocalDateTime(shift.ends_at, event.timezone))
    setNotes(shift.notes)
    setFormOpen(true)
  }

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    if (!volunteerId || !task.trim() || !startsAt || !endsAt) {
      toast.error('Relawan, tugas, serta waktu mulai dan selesai wajib diisi.')
      return
    }
    const startIso = toIsoDateTime(startsAt, event.timezone)
    const endIso = toIsoDateTime(endsAt, event.timezone)
    if (Date.parse(endIso) <= Date.parse(startIso)) {
      toast.error('Waktu selesai harus setelah waktu mulai.')
      return
    }
    const payload: VolunteerShiftInput = {
      volunteer_id: volunteerId,
      session_id: sessionId || null,
      task: task.trim(),
      location: location.trim(),
      starts_at: startIso,
      ends_at: endIso,
      notes: notes.trim(),
    }
    if (editingId) {
      update.mutate(
        { shiftId: editingId, body: payload },
        {
          onSuccess: () => {
            resetForm()
            toast.success('Jadwal giliran diperbarui')
          },
          onError: (err) => toast.error(axiosErrorMessage(err)),
        },
      )
      return
    }
    create.mutate(payload, {
      onSuccess: () => {
        resetForm()
        toast.success('Jadwal giliran ditambahkan')
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  function handleDelete(shift: EventVolunteerShift) {
    remove.mutate(shift.id, {
      onSuccess: () => {
        if (editingId === shift.id) resetForm()
        toast.success(`Jadwal ${shift.task} dihapus`)
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  return (
    <div className="flex flex-col gap-5">
      {volunteers.length === 0 && !volunteersQuery.isPending && (
        <p className="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground">
          Tambahkan relawan terlebih dahulu pada tab Daftar Relawan sebelum membuat jadwal giliran.
        </p>
      )}

      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm text-muted-foreground">
          Total: <strong>{shifts.length}</strong> jadwal giliran
        </p>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            disabled={shiftsQuery.isFetching}
            onClick={() => void shiftsQuery.refetch()}
          >
            <RefreshCw className={shiftsQuery.isFetching ? 'animate-spin' : ''} />
            Muat ulang
          </Button>
          <Button size="sm" disabled={volunteers.length === 0} onClick={openAdd}>
            <Plus />
            Tambah jadwal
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
              <CalendarClock className="size-4" />
              {editingId ? 'Ubah jadwal giliran' : 'Tambah jadwal giliran'}
            </DialogTitle>
            <DialogDescription>
              Atur penugasan, pos jaga, dan rentang waktu giliran relawan.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleSubmit} className="grid gap-4">
            <div className="grid gap-3 sm:grid-cols-2">
              <label className="grid gap-1 text-xs font-medium">
                Relawan *
                <Select required value={volunteerId || undefined} onValueChange={setVolunteerId}>
                  <SelectTrigger>
                    <SelectValue placeholder="Pilih relawan…" />
                  </SelectTrigger>
                  <SelectContent>
                    {volunteers.map((v) => (
                      <SelectItem key={v.id} value={v.id}>
                        {v.name} ({v.role})
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Sesi terkait (opsional)
                <Select
                  value={sessionId || ALL_SESSIONS}
                  onValueChange={(value) => setSessionId(value === ALL_SESSIONS ? '' : value)}
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value={ALL_SESSIONS}>Semua sesi / umum</SelectItem>
                    {sessions.map((s) => (
                      <SelectItem key={s.id} value={s.id}>
                        {s.title}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Tugas *
                <Input
                  required
                  value={task}
                  onChange={(e) => setTask(e.target.value)}
                  placeholder="Mis. Jaga meja registrasi"
                  maxLength={200}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Lokasi / pos
                <Input
                  value={location}
                  onChange={(e) => setLocation(e.target.value)}
                  placeholder="Mis. Gerbang Utama"
                  maxLength={200}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Mulai ({event.timezone}) *
                <Input
                  required
                  type="datetime-local"
                  value={startsAt}
                  onChange={(e) => setStartsAt(e.target.value)}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium">
                Selesai ({event.timezone}) *
                <Input
                  required
                  type="datetime-local"
                  value={endsAt}
                  onChange={(e) => setEndsAt(e.target.value)}
                />
              </label>
              <label className="grid gap-1 text-xs font-medium sm:col-span-2">
                Catatan (opsional)
                <Textarea
                  rows={2}
                  value={notes}
                  onChange={(e) => setNotes(e.target.value)}
                  placeholder="Mis. Datang 15 menit lebih awal untuk briefing"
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

      {shiftsQuery.error && (
        <p
          role="alert"
          className="rounded-lg border border-destructive p-3 text-sm text-destructive"
        >
          {axiosErrorMessage(shiftsQuery.error)}
        </p>
      )}
      {!shiftsQuery.error && shiftsQuery.isPending && (
        <p role="status" className="text-sm text-muted-foreground">
          Memuat jadwal giliran…
        </p>
      )}
      {!shiftsQuery.error && !shiftsQuery.isPending && shifts.length === 0 && (
        <p className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
          Belum ada jadwal giliran untuk acara ini.
        </p>
      )}

      {shifts.length > 0 && (
        <div className="overflow-x-auto rounded-xl border">
          <table className="w-full text-left text-sm">
            <thead className="border-b bg-muted/40 text-xs text-muted-foreground">
              <tr>
                <th className="px-3 py-2.5">Waktu</th>
                <th className="px-3 py-2.5">Relawan</th>
                <th className="px-3 py-2.5">Tugas & Pos</th>
                <th className="px-3 py-2.5 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {shifts.map((shift) => {
                const { datePart, timeRange } = formatShiftRange(
                  shift.starts_at,
                  shift.ends_at,
                  event.timezone,
                )
                return (
                  <tr key={shift.id}>
                    <td className="px-3 py-2.5 text-xs tabular-nums">
                      <div className="font-medium">{datePart}</div>
                      <div className="text-muted-foreground">{timeRange}</div>
                    </td>
                    <td className="px-3 py-2.5 text-xs">
                      <div className="font-medium wrap-anywhere">{shift.volunteer_name}</div>
                      <div className="text-muted-foreground">{shift.volunteer_role}</div>
                    </td>
                    <td className="px-3 py-2.5 text-xs">
                      <div className="font-medium wrap-anywhere">{shift.task}</div>
                      <div className="text-muted-foreground wrap-anywhere">
                        {[shift.location, shift.session_title].filter(Boolean).join(' · ')}
                      </div>
                      {shift.notes && (
                        <div className="mt-0.5 text-muted-foreground wrap-anywhere">
                          {shift.notes}
                        </div>
                      )}
                    </td>
                    <td className="px-3 py-2.5 text-right">
                      <div className="flex justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-label={`Ubah jadwal ${shift.task}`}
                          onClick={() => startEdit(shift)}
                        >
                          <Pencil />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-destructive hover:text-destructive"
                          aria-label={`Hapus jadwal ${shift.task}`}
                          disabled={remove.isPending}
                          onClick={() => handleDelete(shift)}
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
