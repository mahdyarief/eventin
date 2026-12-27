import { useMutation, useQuery } from '@tanstack/react-query'
import { Plus, RefreshCw, Search, Upload } from 'lucide-react'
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
import { Input } from '@/components/ui/input'
import { useDebounce } from '@/hooks/use-debounce'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { Attendee, AttendeeStatusFilter, IssuedTicket } from '@/lib/api/models/attendee'
import { attendeeQueries } from '@/lib/api/queries/attendees'

import { AttendeeForm } from './AttendeeForm'
import { AttendeeImportPanel } from './AttendeeImportPanel'
import { AttendeeTable } from './AttendeeTable'
import { IssuedTicketCard } from './IssuedTicketCard'

type FormState = { mode: 'add' } | { mode: 'edit'; attendee: Attendee }
type ConfirmState = { mode: 'revoke' | 'resend'; attendee: Attendee }

const filterOptions: { value: AttendeeStatusFilter; label: string }[] = [
  { value: 'all', label: 'Semua status' },
  { value: 'checked_in', label: 'Hadir' },
  { value: 'not_checked_in', label: 'Belum hadir' },
  { value: 'revoked', label: 'Dibatalkan' },
]

export default function AttendeeManager({ event }: { event: ManagedEvent }) {
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState<AttendeeStatusFilter>('all')
  const [formState, setFormState] = useState<FormState>()
  const [confirmState, setConfirmState] = useState<ConfirmState>()
  const [issued, setIssued] = useState<{ heading: string; ticket: IssuedTicket }>()
  const [showImport, setShowImport] = useState(false)

  const debouncedSearch = useDebounce({ value: search.trim(), delay: 250 })
  const list = useQuery(attendeeQueries.list(event.id, debouncedSearch, status))
  const add = useMutation(attendeeQueries.add(event.id))
  const update = useMutation(attendeeQueries.update(event.id))
  const revoke = useMutation(attendeeQueries.revoke(event.id))
  const resend = useMutation(attendeeQueries.resend(event.id))

  const remaining = Math.max(event.capacity - event.registered, 0)
  const busyId = revoke.isPending || resend.isPending ? confirmState?.attendee.id : undefined

  function openAdd() {
    add.reset()
    setFormState({ mode: 'add' })
  }

  function openEdit(attendee: Attendee) {
    update.reset()
    setFormState({ mode: 'edit', attendee })
  }

  function handleConfirm() {
    if (!confirmState) return
    const { mode, attendee } = confirmState
    if (mode === 'revoke') {
      revoke.mutate(attendee.id, {
        onSuccess: () => {
          toast.success(`Tiket ${attendee.name} dicabut`)
          setConfirmState(undefined)
        },
        onError: (err) => {
          toast.error(axiosErrorMessage(err))
          setConfirmState(undefined)
        },
      })
      return
    }
    resend.mutate(attendee.id, {
      onSuccess: (ticket) => {
        setIssued({ heading: 'Tiket baru diterbitkan', ticket })
        toast.success(
          ticket.email_sent
            ? `Tiket baru dikirim ke ${attendee.email}`
            : `Tiket baru dibuat untuk ${attendee.name} (email belum terkirim)`,
        )
        setConfirmState(undefined)
      },
      onError: (err) => {
        toast.error(axiosErrorMessage(err))
        setConfirmState(undefined)
      },
    })
  }

  const isRevokeConfirm = confirmState?.mode === 'revoke'

  return (
    <div className="grid gap-4 px-5 pb-6">
      <div className="grid grid-cols-3 gap-3 rounded-xl border bg-muted/30 p-3 text-sm">
        <div>
          <span className="text-muted-foreground">Terdaftar</span>
          <p className="text-xl font-semibold tabular-nums">{event.registered}</p>
        </div>
        <div>
          <span className="text-muted-foreground">Hadir</span>
          <p className="text-xl font-semibold tabular-nums">{event.checked_in}</p>
        </div>
        <div>
          <span className="text-muted-foreground">Sisa kuota</span>
          <p className="text-xl font-semibold tabular-nums">{remaining}</p>
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <div className="relative min-w-[14rem] flex-1">
          <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Cari nama, email, atau WhatsApp…"
            className="pl-9"
          />
        </div>
        <select
          aria-label="Filter status peserta"
          value={status}
          onChange={(e) => setStatus(e.target.value as AttendeeStatusFilter)}
          className="h-10 rounded-md border bg-background px-3 text-sm"
        >
          {filterOptions.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
        <Button
          variant="outline"
          size="icon"
          aria-label="Perbarui daftar peserta"
          disabled={list.isFetching}
          onClick={() => list.refetch()}
        >
          <RefreshCw className={list.isFetching ? 'animate-spin' : ''} />
        </Button>
        <Button variant="outline" onClick={() => setShowImport((prev) => !prev)}>
          <Upload />
          Impor CSV/Excel
        </Button>
        <Button onClick={openAdd} disabled={remaining === 0}>
          <Plus />
          Tambah peserta
        </Button>
      </div>

      {showImport && (
        <AttendeeImportPanel eventId={event.id} onClose={() => setShowImport(false)} />
      )}

      {formState?.mode === 'add' && (
        <AttendeeForm
          pending={add.isPending}
          error={add.error}
          submitLabel="Tambah peserta"
          onCancel={() => setFormState(undefined)}
          onSubmit={(payload) => {
            add.mutate(payload, {
              onSuccess: (created) => {
                setIssued({ heading: 'Peserta ditambahkan', ticket: created.ticket })
                setFormState(undefined)
                toast.success(`${created.attendee.name} ditambahkan`)
              },
            })
          }}
        />
      )}

      {formState?.mode === 'edit' && (
        <AttendeeForm
          key={formState.attendee.id}
          initial={formState.attendee}
          pending={update.isPending}
          error={update.error}
          submitLabel="Simpan perubahan"
          onCancel={() => setFormState(undefined)}
          onSubmit={(payload) => {
            update.mutate(
              { registrationId: formState.attendee.id, body: payload },
              {
                onSuccess: () => {
                  setFormState(undefined)
                  toast.success('Data peserta diperbarui')
                },
              },
            )
          }}
        />
      )}

      {issued && (
        <IssuedTicketCard
          ticket={issued.ticket}
          heading={issued.heading}
          onClose={() => setIssued(undefined)}
        />
      )}

      {list.error && (
        <p
          role="alert"
          className="rounded-lg border border-destructive p-4 text-sm text-destructive"
        >
          {axiosErrorMessage(list.error)}
        </p>
      )}
      {!list.error && list.isPending && (
        <p role="status" className="text-sm text-muted-foreground">
          Memuat peserta…
        </p>
      )}
      {!list.error && list.data && (
        <AttendeeTable
          attendees={list.data}
          timezone={event.timezone}
          busyId={busyId}
          onEdit={openEdit}
          onResend={(attendee) => setConfirmState({ mode: 'resend', attendee })}
          onRevoke={(attendee) => setConfirmState({ mode: 'revoke', attendee })}
        />
      )}

      <AlertDialog
        open={Boolean(confirmState)}
        onOpenChange={(open) => {
          if (!open) setConfirmState(undefined)
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {isRevokeConfirm ? 'Cabut tiket peserta?' : 'Kirim ulang info tiket?'}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {isRevokeConfirm
                ? `Tiket milik ${confirmState?.attendee.name ?? ''} akan dinonaktifkan dan tidak dapat digunakan untuk check-in.`
                : `Sistem akan menerbitkan QR dan kode tiket baru untuk ${confirmState?.attendee.name ?? ''}. QR lama akan otomatis nonaktif setelah tindakan ini.`}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Batal</AlertDialogCancel>
            <AlertDialogAction
              variant={isRevokeConfirm ? 'destructive' : 'primary'}
              onClick={handleConfirm}
            >
              {isRevokeConfirm ? 'Ya, cabut tiket' : 'Ya, terbitkan & kirim'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
