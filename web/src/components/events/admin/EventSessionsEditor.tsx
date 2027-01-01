import { useMutation, useQuery } from '@tanstack/react-query'
import { ArrowDown, ArrowUp, MoreHorizontal, Plus, Trash2 } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { toast } from 'sonner'

import EmptyState from '@/components/block/common/empty-state'
import { LoadingState } from '@/components/block/common/loading-state'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSession, EventSessionInput, ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

interface DraftSession {
  key: string
  title: string
  starts_at: string
  ends_at: string
  location: string
  speaker: string
  gate: string
  capacity: string
}

const zoneOffsets: Record<string, string> = {
  'Asia/Jakarta': '+07:00',
  'Asia/Makassar': '+08:00',
  'Asia/Jayapura': '+09:00',
  UTC: '+00:00',
}

function getZoneOffset(timezone: string): string {
  return zoneOffsets[timezone] ?? '+00:00'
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
  const offset = getZoneOffset(timezone)
  return new Date(`${localValue}:00${offset}`).toISOString()
}

function fromServerSessions(sessions: EventSession[], timezone: string): DraftSession[] {
  return sessions.map((session) => ({
    key: session.id,
    title: session.title,
    starts_at: toLocalDateTime(session.starts_at, timezone),
    ends_at: toLocalDateTime(session.ends_at, timezone),
    location: session.location,
    speaker: session.speaker,
    gate: session.gate ?? '',
    capacity: session.capacity != null ? String(session.capacity) : '',
  }))
}

function buildDefaultDraft(event: ManagedEvent, previous?: DraftSession): DraftSession {
  const fallbackStart = new Date(event.starts_at)
  const startIso = previous?.ends_at
    ? toIsoDateTime(previous.ends_at, event.timezone)
    : fallbackStart.toISOString()
  const startMs = Date.parse(startIso)
  const endIso = new Date(startMs + 60 * 60 * 1000).toISOString()
  return {
    key: crypto.randomUUID(),
    title: '',
    starts_at: toLocalDateTime(startIso, event.timezone),
    ends_at: toLocalDateTime(endIso, event.timezone),
    location: previous?.location || event.location,
    speaker: '',
    gate: '',
    capacity: '',
  }
}

export function EventSessionsEditor({
  event,
  onDone,
}: {
  event: ManagedEvent
  onDone: () => void
}) {
  const sessionsQuery = useQuery(adminEventQueries.sessions(event.id))

  if (sessionsQuery.isPending) {
    return <LoadingState label="Memuat rundown sesi…" className="px-5" />
  }

  if (sessionsQuery.error) {
    return (
      <div className="space-y-3 px-5 py-6">
        <p
          role="alert"
          className="rounded-lg border border-destructive p-3 text-sm text-destructive"
        >
          {axiosErrorMessage(sessionsQuery.error)}
        </p>
        <Button variant="outline" onClick={() => void sessionsQuery.refetch()}>
          Coba lagi
        </Button>
      </div>
    )
  }

  return (
    <SessionsForm
      key={sessionsQuery.dataUpdatedAt}
      event={event}
      initial={fromServerSessions(sessionsQuery.data ?? [], event.timezone)}
      onDone={onDone}
    />
  )
}

function SessionsForm({
  event,
  initial,
  onDone,
}: {
  event: ManagedEvent
  initial: DraftSession[]
  onDone: () => void
}) {
  const [items, setItems] = useState<DraftSession[]>(initial)
  const [validation, setValidation] = useState('')
  const save = useMutation(adminEventQueries.replaceSessions(event.id))

  function updateItem(index: number, patch: Partial<DraftSession>) {
    setItems((prev) => prev.map((item, i) => (i === index ? { ...item, ...patch } : item)))
  }

  function addItem() {
    setItems((prev) => [...prev, buildDefaultDraft(event, prev[prev.length - 1])])
  }

  function removeItem(index: number) {
    setItems((prev) => prev.filter((_, i) => i !== index))
  }

  function moveItem(index: number, direction: -1 | 1) {
    const target = index + direction
    if (target < 0 || target >= items.length) return
    setItems((prev) => {
      const next = [...prev]
      const [moved] = next.splice(index, 1)
      next.splice(target, 0, moved)
      return next
    })
  }

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    const payload: EventSessionInput[] = []
    for (let i = 0; i < items.length; i += 1) {
      const item = items[i]
      const title = item.title.trim()
      if (!title) {
        setValidation(`Sesi ${i + 1}: judul sesi wajib diisi.`)
        return
      }
      if (!item.starts_at || !item.ends_at) {
        setValidation(`Sesi ${i + 1}: waktu mulai dan selesai wajib diisi.`)
        return
      }
      const startsAt = toIsoDateTime(item.starts_at, event.timezone)
      const endsAt = toIsoDateTime(item.ends_at, event.timezone)
      if (Date.parse(endsAt) <= Date.parse(startsAt)) {
        setValidation(`Sesi ${i + 1}: waktu selesai harus setelah waktu mulai.`)
        return
      }
      const rawCapacity = item.capacity.trim()
      const parsedCapacity = rawCapacity ? Number(rawCapacity) : null
      if (parsedCapacity !== null && (!Number.isInteger(parsedCapacity) || parsedCapacity < 1)) {
        setValidation(`Sesi ${i + 1}: kapasitas sesi minimal 1 peserta.`)
        return
      }
      payload.push({
        title,
        starts_at: startsAt,
        ends_at: endsAt,
        location: item.location.trim(),
        speaker: item.speaker.trim(),
        gate: item.gate.trim(),
        capacity: parsedCapacity,
        sort_order: i,
      })
    }
    setValidation('')
    save.mutate(
      { id: event.id, sessions: payload },
      {
        onSuccess: () => {
          toast.success('Rundown sesi disimpan.')
          onDone()
        },
      },
    )
  }

  const errorMessage = validation || (save.error ? axiosErrorMessage(save.error) : '')

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-5 px-5 pb-6">
      <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
        <p className="text-sm text-muted-foreground">
          Zona waktu: <span className="font-medium text-foreground">{event.timezone}</span>
        </p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={addItem}
          disabled={items.length >= 50}
        >
          <Plus />
          Tambah sesi
        </Button>
      </div>

      {items.length === 0 && (
        <EmptyState
          framed
          title="Belum ada sesi rundown"
          description="Tambahkan sesi untuk menampilkan susunan acara di halaman publik."
        />
      )}

      <div className="grid gap-4">
        {items.map((item, index) => (
          <fieldset
            key={item.key}
            className="grid gap-3 rounded-xl border bg-card p-4 shadow-xs [&_label]:grid [&_label]:gap-1 [&_label]:text-sm [&_label]:font-medium"
          >
            <div className="flex items-center justify-between gap-2">
              <legend className="text-sm font-semibold">Sesi {index + 1}</legend>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    className="px-2"
                    aria-label={`Menu aksi sesi ${index + 1}`}
                  >
                    <MoreHorizontal />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="w-44">
                  <DropdownMenuGroup>
                    <DropdownMenuItem disabled={index === 0} onSelect={() => moveItem(index, -1)}>
                      <ArrowUp />
                      Pindahkan ke atas
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      disabled={index === items.length - 1}
                      onSelect={() => moveItem(index, 1)}
                    >
                      <ArrowDown />
                      Pindahkan ke bawah
                    </DropdownMenuItem>
                  </DropdownMenuGroup>
                  <DropdownMenuSeparator />
                  <DropdownMenuGroup>
                    <DropdownMenuItem variant="destructive" onSelect={() => removeItem(index)}>
                      <Trash2 />
                      Hapus sesi
                    </DropdownMenuItem>
                  </DropdownMenuGroup>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>

            <label>
              Judul sesi
              <Input
                required
                maxLength={200}
                value={item.title}
                onChange={(e) => updateItem(index, { title: e.target.value })}
                placeholder="Contoh: Pembukaan & Tilawah"
              />
            </label>

            <div className="grid gap-3 sm:grid-cols-2">
              <label>
                Waktu mulai
                <Input
                  type="datetime-local"
                  required
                  value={item.starts_at}
                  onChange={(e) => updateItem(index, { starts_at: e.target.value })}
                />
              </label>
              <label>
                Waktu selesai
                <Input
                  type="datetime-local"
                  required
                  value={item.ends_at}
                  onChange={(e) => updateItem(index, { ends_at: e.target.value })}
                />
              </label>
            </div>

            <div className="grid gap-3 sm:grid-cols-2">
              <label>
                Pemateri <span className="font-normal text-muted-foreground">(opsional)</span>
                <Input
                  maxLength={200}
                  value={item.speaker}
                  onChange={(e) => updateItem(index, { speaker: e.target.value })}
                  placeholder="Nama ustadz / narasumber"
                />
              </label>
              <label>
                Lokasi <span className="font-normal text-muted-foreground">(opsional)</span>
                <Input
                  maxLength={250}
                  value={item.location}
                  onChange={(e) => updateItem(index, { location: e.target.value })}
                  placeholder="Aula utama / Ruang B"
                />
              </label>
              <label>
                Gerbang sesi <span className="font-normal text-muted-foreground">(opsional)</span>
                <Input
                  maxLength={150}
                  value={item.gate}
                  onChange={(e) => updateItem(index, { gate: e.target.value })}
                  placeholder="Ikuti gerbang acara"
                />
              </label>
              <label>
                Kapasitas sesi <span className="font-normal text-muted-foreground">(opsional)</span>
                <Input
                  type="number"
                  min={1}
                  value={item.capacity}
                  onChange={(e) => updateItem(index, { capacity: e.target.value })}
                  placeholder="Ikuti kuota acara"
                />
              </label>
            </div>
          </fieldset>
        ))}
      </div>

      {errorMessage && (
        <p
          role="alert"
          className="rounded-lg border border-destructive p-3 text-sm text-destructive"
        >
          {errorMessage}
        </p>
      )}

      <div className="flex items-center justify-end gap-2 border-t pt-4">
        <Button type="button" variant="outline" onClick={onDone} disabled={save.isPending}>
          Batal
        </Button>
        <Button type="submit" disabled={save.isPending}>
          {save.isPending ? 'Menyimpan…' : 'Simpan rundown'}
        </Button>
      </div>
    </form>
  )
}
