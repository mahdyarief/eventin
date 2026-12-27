import { useMutation } from '@tanstack/react-query'
import { FileSpreadsheet, Upload, X } from 'lucide-react'
import { type ChangeEvent, useState } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { AttendeeImportRowStatus, AttendeeImportSummary } from '@/lib/api/models/attendee'
import { attendeeQueries } from '@/lib/api/queries/attendees'

const statusBadge: Record<AttendeeImportRowStatus, { label: string; className: string }> = {
  valid: { label: 'Siap impor', className: 'bg-emerald-500/15 text-emerald-700' },
  imported: { label: 'Diimpor', className: 'bg-emerald-500/15 text-emerald-700' },
  duplicate_file: { label: 'Duplikat file', className: 'bg-amber-500/15 text-amber-800' },
  duplicate_existing: { label: 'Sudah terdaftar', className: 'bg-amber-500/15 text-amber-800' },
  invalid: { label: 'Tidak valid', className: 'bg-destructive/15 text-destructive' },
  over_quota: { label: 'Melebihi kuota', className: 'bg-destructive/15 text-destructive' },
}

export function AttendeeImportPanel({
  eventId,
  onClose,
}: {
  eventId: string
  onClose: () => void
}) {
  const [file, setFile] = useState<File>()
  const [summary, setSummary] = useState<AttendeeImportSummary>()
  const [committed, setCommitted] = useState(false)

  const preview = useMutation(attendeeQueries.previewImport(eventId))
  const commit = useMutation(attendeeQueries.commitImport(eventId))

  function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
    const selected = event.target.files?.[0]
    setCommitted(false)
    setSummary(undefined)
    preview.reset()
    commit.reset()
    setFile(selected)
    if (!selected) return
    preview.mutate(selected, {
      onSuccess: (result) => setSummary(result),
    })
  }

  function handleImport() {
    if (!file || committed) return
    commit.mutate(file, {
      onSuccess: (result) => {
        setSummary(result)
        setCommitted(true)
        toast.success(`${result.imported_count} peserta berhasil diimpor`)
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  const error = preview.error ?? commit.error
  const skippedCount = summary
    ? summary.duplicate_count + summary.invalid_count + summary.over_quota_count
    : 0

  return (
    <section className="grid gap-3 rounded-xl border bg-muted/20 p-4">
      <div className="flex items-start justify-between gap-2">
        <div className="grid gap-1">
          <h3 className="flex items-center gap-2 text-sm font-semibold">
            <FileSpreadsheet className="size-4" />
            Impor peserta dari CSV atau Excel (.xlsx)
          </h3>
          <p className="text-xs text-muted-foreground">
            Kolom wajib: <code>nama</code>/<code>name</code> dan <code>email</code>. Kolom opsional:{' '}
            <code>whatsapp</code>/<code>phone</code>. Maksimal 2.000 baris (5 MB).
          </p>
        </div>
        <Button variant="ghost" size="icon" aria-label="Tutup panel impor" onClick={onClose}>
          <X className="size-4" />
        </Button>
      </div>

      <label className="flex cursor-pointer flex-wrap items-center gap-3 rounded-lg border border-dashed bg-background px-4 py-3 text-sm hover:bg-muted/40">
        <Upload className="size-4 text-muted-foreground" />
        <span className="flex-1 truncate">
          {file ? file.name : 'Pilih file .csv atau .xlsx untuk melihat pratinjau'}
        </span>
        <input
          type="file"
          accept=".csv,.xlsx"
          className="sr-only"
          disabled={preview.isPending || commit.isPending}
          onChange={handleFileChange}
        />
      </label>

      {preview.isPending && (
        <p role="status" className="text-xs text-muted-foreground">
          Memeriksa isi file dan kuota acara…
        </p>
      )}

      {error && (
        <p
          role="alert"
          className="rounded-md border border-destructive p-3 text-xs text-destructive"
        >
          {axiosErrorMessage(error)}
        </p>
      )}

      {summary && (
        <div className="grid gap-3">
          <div className="grid grid-cols-2 gap-2 text-xs sm:grid-cols-5">
            <Stat label="Total baris" value={summary.total_rows} />
            <Stat
              label={committed ? 'Berhasil diimpor' : 'Siap impor'}
              value={committed ? summary.imported_count : summary.valid_count}
            />
            <Stat label="Duplikat" value={summary.duplicate_count} />
            <Stat label="Tidak valid" value={summary.invalid_count} />
            <Stat label="Melebihi kuota" value={summary.over_quota_count} />
          </div>

          <p className="text-xs text-muted-foreground">
            Kuota acara: {summary.registered}/{summary.capacity} terdaftar ({summary.remaining}{' '}
            tersisa).
            {committed && skippedCount > 0 && ` ${skippedCount} baris dilewati.`}
          </p>

          <div className="max-h-64 overflow-auto rounded-lg border bg-background">
            <table className="w-full text-left text-xs">
              <thead className="sticky top-0 border-b bg-muted/80 text-muted-foreground backdrop-blur">
                <tr>
                  <th className="px-3 py-2 font-medium">Baris</th>
                  <th className="px-3 py-2 font-medium">Nama</th>
                  <th className="px-3 py-2 font-medium">Email</th>
                  <th className="px-3 py-2 font-medium">Status</th>
                  <th className="px-3 py-2 font-medium">Keterangan</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {summary.rows.map((row) => {
                  const badge = statusBadge[row.status]
                  return (
                    <tr key={`${row.row}-${row.email}`}>
                      <td className="px-3 py-2 tabular-nums text-muted-foreground">{row.row}</td>
                      <td className="px-3 py-2">{row.name || '—'}</td>
                      <td className="px-3 py-2">{row.email || '—'}</td>
                      <td className="px-3 py-2">
                        <span
                          className={`inline-flex rounded-full px-2 py-0.5 font-medium whitespace-nowrap ${badge.className}`}
                        >
                          {badge.label}
                        </span>
                      </td>
                      <td className="px-3 py-2 text-muted-foreground">{row.reason || '—'}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>

          <div className="flex flex-wrap items-center justify-end gap-2">
            <Button variant="outline" size="sm" onClick={onClose}>
              {committed ? 'Selesai' : 'Batal'}
            </Button>
            {!committed && (
              <Button
                size="sm"
                disabled={summary.valid_count === 0 || commit.isPending}
                onClick={handleImport}
              >
                {commit.isPending ? 'Mengimpor…' : `Impor ${summary.valid_count} peserta`}
              </Button>
            )}
          </div>
        </div>
      )}
    </section>
  )
}

function Stat({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-lg border bg-background px-3 py-2">
      <span className="text-muted-foreground">{label}</span>
      <p className="text-base font-semibold tabular-nums">{value}</p>
    </div>
  )
}
