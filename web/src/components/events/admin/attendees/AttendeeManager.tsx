import { useMutation, useQuery } from '@tanstack/react-query'
import { Download, Plus, RefreshCw, Search, Upload } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { downloadBlob } from '@/components/events/admin/download-blob'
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
import type {
  Attendee,
  AttendeeBulkAction,
  AttendeeBulkItem,
  AttendeeStatusFilter,
  IssuedTicket,
} from '@/lib/api/models/attendee'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { attendeeQueries } from '@/lib/api/queries/attendees'
import { whatsappTemplateQueries } from '@/lib/api/queries/whatsapp'

import { AttendeeBulkBar } from './AttendeeBulkBar'
import { AttendeeForm } from './AttendeeForm'
import { AttendeeImportPanel } from './AttendeeImportPanel'
import { AttendeeTable } from './AttendeeTable'
import { CheckInCorrectionDialog } from './CheckInCorrectionDialog'
import { IssuedTicketCard } from './IssuedTicketCard'

type FormState = { mode: 'add' } | { mode: 'edit'; attendee: Attendee }
type ConfirmState =
  | { scope: 'single'; mode: AttendeeBulkAction; attendee: Attendee }
  | { scope: 'bulk'; mode: AttendeeBulkAction; ids: string[] }

const filterOptions: { value: AttendeeStatusFilter; label: string }[] = [
  { value: 'all', label: 'Semua status' },
  { value: 'pending', label: 'Menunggu persetujuan' },
  { value: 'not_checked_in', label: 'Belum hadir' },
  { value: 'checked_in', label: 'Hadir' },
  { value: 'checked_out', label: 'Check-out' },
  { value: 'revoked', label: 'Dibatalkan' },
  { value: 'rejected', label: 'Ditolak' },
]

function confirmCopy(state?: ConfirmState) {
  if (!state) return { title: '', description: '', action: '', destructive: false }
  const isRevoke = state.mode === 'revoke'
  if (state.scope === 'bulk') {
    const count = state.ids.length
    return isRevoke
      ? {
          title: `Cabut ${count} tiket peserta?`,
          description: `${count} tiket yang dipilih akan dinonaktifkan dan tidak dapat digunakan untuk check-in.`,
          action: `Ya, cabut ${count} tiket`,
          destructive: true,
        }
      : {
          title: `Kirim ulang ${count} tiket peserta?`,
          description: `Sistem akan menerbitkan QR dan kode baru untuk ${count} peserta yang dipilih. Seluruh QR lama mereka akan otomatis nonaktif.`,
          action: `Ya, kirim ulang ${count} tiket`,
          destructive: false,
        }
  }
  return isRevoke
    ? {
        title: 'Cabut tiket peserta?',
        description: `Tiket milik ${state.attendee.name} akan dinonaktifkan dan tidak dapat digunakan untuk check-in.`,
        action: 'Ya, cabut tiket',
        destructive: true,
      }
    : {
        title: 'Kirim ulang info tiket?',
        description: `Sistem akan menerbitkan QR dan kode tiket baru untuk ${state.attendee.name}. QR lama akan otomatis nonaktif setelah tindakan ini.`,
        action: 'Ya, terbitkan & kirim',
        destructive: false,
      }
}

export default function AttendeeManager({ event }: { event: ManagedEvent }) {
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState<AttendeeStatusFilter>('all')
  const [formState, setFormState] = useState<FormState>()
  const [confirmState, setConfirmState] = useState<ConfirmState>()
  const [correcting, setCorrecting] = useState<Attendee>()
  const [issued, setIssued] = useState<{
    heading: string
    ticket: IssuedTicket
    phone?: string
  }>()
  const [showImport, setShowImport] = useState(false)
  const [selectedIds, setSelectedIds] = useState<Set<string>>(() => new Set())
  const [bulkFailures, setBulkFailures] = useState<AttendeeBulkItem[]>([])

  const debouncedSearch = useDebounce({ value: search.trim(), delay: 250 })
  const list = useQuery(attendeeQueries.list(event.id, debouncedSearch, status))
  const waTemplate = useQuery(whatsappTemplateQueries.event(event.id))
  const add = useMutation(attendeeQueries.add(event.id))
  const update = useMutation(attendeeQueries.update(event.id))
  const revoke = useMutation(attendeeQueries.revoke(event.id))
  const resend = useMutation(attendeeQueries.resend(event.id))
  const approve = useMutation(attendeeQueries.approve(event.id))
  const reject = useMutation(attendeeQueries.reject(event.id))
  const bulk = useMutation(attendeeQueries.bulk(event.id))
  const correctCheckIn = useMutation(adminEventQueries.correctCheckIn(event.id))
  const download = useMutation(adminEventQueries.download())

  const remaining = Math.max(event.capacity - event.registered, 0)
  const singleBusy = revoke.isPending || resend.isPending || approve.isPending || reject.isPending
  const busyId =
    (approve.isPending && approve.variables?.registrationId) ||
    (reject.isPending && reject.variables?.registrationId) ||
    (singleBusy && confirmState?.scope === 'single' ? confirmState.attendee.id : undefined)
  const activeSelectedIds = (list.data ?? [])
    .filter((attendee) => attendee.status === 'not_checked_in' && selectedIds.has(attendee.id))
    .map((attendee) => attendee.id)

  function openAdd() {
    add.reset()
    setFormState({ mode: 'add' })
  }

  function openEdit(attendee: Attendee) {
    update.reset()
    setFormState({ mode: 'edit', attendee })
  }

  function toggleOne(id: string) {
    setSelectedIds((prev) => {
      const next = new Set(prev)
      if (next.has(id)) {
        next.delete(id)
        return next
      }
      next.add(id)
      return next
    })
  }

  function toggleAll(ids: string[]) {
    setSelectedIds((prev) => {
      const allSelected = ids.length > 0 && ids.every((id) => prev.has(id))
      if (allSelected) return new Set()
      return new Set(ids)
    })
  }

  function exportXlsx() {
    download.mutate(
      { id: event.id, format: 'xlsx' },
      {
        onSuccess: (blob) => downloadBlob(blob, `peserta-${event.slug}.xlsx`),
        onError: () => toast.error('Gagal mengunduh file XLSX. Coba lagi.'),
      },
    )
  }

  function runSingleConfirm(mode: AttendeeBulkAction, attendee: Attendee) {
    if (mode === 'revoke') {
      revoke.mutate(attendee.id, {
        onSuccess: () => {
          toast.success(`Tiket ${attendee.name} dicabut`)
          setSelectedIds((prev) => {
            const next = new Set(prev)
            next.delete(attendee.id)
            return next
          })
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
        setIssued({ heading: 'Tiket baru diterbitkan', ticket, phone: attendee.phone })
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

  function runBulkConfirm(mode: AttendeeBulkAction, ids: string[]) {
    bulk.mutate(
      { action: mode, registration_ids: ids },
      {
        onSuccess: (result) => {
          const failures = result.items.filter((item) => item.status === 'failed')
          setBulkFailures(failures)
          setSelectedIds(new Set())
          setConfirmState(undefined)
          if (failures.length === 0) {
            const unsent = result.items.filter(
              (item) => item.status === 'ok' && mode === 'resend' && !item.email_sent,
            ).length
            const suffix = unsent > 0 ? ` (${unsent} email belum terkirim)` : ''
            toast.success(`${result.success_count} peserta berhasil diproses${suffix}`)
            return
          }
          toast.warning(`${result.success_count} berhasil, ${result.failed_count} gagal diproses`)
        },
        onError: (err) => {
          toast.error(axiosErrorMessage(err))
          setConfirmState(undefined)
        },
      },
    )
  }

  function handleConfirm() {
    if (!confirmState) return
    if (confirmState.scope === 'bulk') {
      runBulkConfirm(confirmState.mode, confirmState.ids)
      return
    }
    runSingleConfirm(confirmState.mode, confirmState.attendee)
  }

  const copy = confirmCopy(confirmState)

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
        <Button variant="outline" disabled={download.isPending} onClick={exportXlsx}>
          <Download />
          XLSX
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

      <AttendeeBulkBar
        count={activeSelectedIds.length}
        pending={bulk.isPending}
        onResend={() => setConfirmState({ scope: 'bulk', mode: 'resend', ids: activeSelectedIds })}
        onRevoke={() => setConfirmState({ scope: 'bulk', mode: 'revoke', ids: activeSelectedIds })}
        onClear={() => setSelectedIds(new Set())}
      />

      {bulkFailures.length > 0 && (
        <div
          role="alert"
          className="grid gap-1 rounded-xl border border-destructive/50 bg-destructive/5 p-3 text-sm"
        >
          <div className="flex items-center justify-between gap-2 font-medium text-destructive">
            <span>{bulkFailures.length} peserta gagal diproses</span>
            <Button variant="ghost" size="sm" onClick={() => setBulkFailures([])}>
              Tutup
            </Button>
          </div>
          <ul className="list-inside list-disc text-xs text-muted-foreground">
            {bulkFailures.slice(0, 5).map((item) => (
              <li key={item.id}>
                {item.name ?? item.id}: {item.reason ?? 'Gagal diproses.'}
              </li>
            ))}
          </ul>
        </div>
      )}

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
                setIssued({
                  heading: 'Peserta ditambahkan',
                  ticket: created.ticket,
                  phone: created.attendee.phone,
                })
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
          event={event}
          phone={issued.phone}
          whatsappTemplate={waTemplate.data?.body}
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
          event={event}
          timezone={event.timezone}
          whatsappTemplate={waTemplate.data?.body}
          busyId={busyId}
          selectedIds={selectedIds}
          onToggleOne={toggleOne}
          onToggleAll={toggleAll}
          onEdit={openEdit}
          onResend={(attendee) => setConfirmState({ scope: 'single', mode: 'resend', attendee })}
          onRevoke={(attendee) => setConfirmState({ scope: 'single', mode: 'revoke', attendee })}
          onApprove={(attendee) =>
            approve.mutate(
              { registrationId: attendee.id },
              {
                onSuccess: (res) => {
                  setIssued({
                    heading: 'Registrasi disetujui',
                    ticket: res.ticket,
                    phone: attendee.phone,
                  })
                  toast.success(
                    res.ticket.email_sent
                      ? `${attendee.name} disetujui & tiket dikirim`
                      : `${attendee.name} disetujui & tiket diterbitkan`,
                  )
                },
                onError: (err) => toast.error(axiosErrorMessage(err)),
              },
            )
          }
          onReject={(attendee) =>
            reject.mutate(
              { registrationId: attendee.id },
              {
                onSuccess: () => toast.success(`Registrasi ${attendee.name} ditolak`),
                onError: (err) => toast.error(axiosErrorMessage(err)),
              },
            )
          }
          onCorrectCheckIn={(attendee) => setCorrecting(attendee)}
        />
      )}

      <CheckInCorrectionDialog
        key={correcting?.id ?? 'closed'}
        attendee={correcting}
        pending={correctCheckIn.isPending}
        onClose={() => setCorrecting(undefined)}
        onSubmit={({ action, gate, reason }) => {
          if (!correcting) return
          correctCheckIn.mutate(
            { registrationId: correcting.id, action, gate, reason },
            {
              onSuccess: () => {
                toast.success('Perubahan kehadiran disimpan & dicatat di audit')
                setCorrecting(undefined)
              },
              onError: (err) => toast.error(axiosErrorMessage(err)),
            },
          )
        }}
      />

      <AlertDialog
        open={Boolean(confirmState)}
        onOpenChange={(open) => {
          if (!open) setConfirmState(undefined)
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{copy.title}</AlertDialogTitle>
            <AlertDialogDescription>{copy.description}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Batal</AlertDialogCancel>
            <AlertDialogAction
              variant={copy.destructive ? 'destructive' : 'primary'}
              onClick={handleConfirm}
            >
              {copy.action}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
