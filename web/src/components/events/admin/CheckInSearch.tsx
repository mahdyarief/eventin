import { useQuery } from '@tanstack/react-query'
import { CheckCircle2, Search } from 'lucide-react'
import { useState } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useDebounce } from '@/hooks/use-debounce'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type {
  CheckInCandidate,
  CheckInCandidateStatus,
  ManagedEvent,
} from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

interface CheckInSearchProps {
  event: ManagedEvent
  disabled: boolean
  onCheckIn: (registrationId: string) => void
  onCheckOut?: (registrationId: string) => void
}

const statusMeta: Record<
  CheckInCandidateStatus,
  { label: string; variant: 'success' | 'secondary' | 'destructive' | 'outline' | 'warning' }
> = {
  not_checked_in: { label: 'Belum hadir', variant: 'outline' },
  checked_in: { label: 'Sudah hadir', variant: 'success' },
  checked_out: { label: 'Check-out', variant: 'secondary' },
  revoked: { label: 'Dicabut', variant: 'destructive' },
  cancelled: { label: 'Dibatalkan', variant: 'destructive' },
  pending: { label: 'Menunggu persetujuan', variant: 'warning' },
  rejected: { label: 'Ditolak', variant: 'destructive' },
}

const areaLabel: Record<string, string> = {
  ikhwan: 'Ikhwan',
  akhwat: 'Akhwat',
}

function candidateDetails(candidate: CheckInCandidate): string[] {
  const details: string[] = []
  if (candidate.session_title) details.push(`Sesi: ${candidate.session_title}`)
  if (candidate.area) details.push(`Area: ${areaLabel[candidate.area] ?? candidate.area}`)
  if (candidate.gate) details.push(`Gerbang: ${candidate.gate}`)
  return details
}

export default function CheckInSearch({
  event,
  disabled,
  onCheckIn,
  onCheckOut,
}: CheckInSearchProps) {
  const [rawQuery, setRawQuery] = useState('')
  const query = useDebounce({ value: rawQuery, delay: 300 }).trim()
  const search = useQuery(adminEventQueries.checkInSearch(event.id, query))
  const items = search.data ?? []

  return (
    <div className="grid gap-3">
      <label className="grid gap-2 font-medium">
        Cari peserta (nama atau nomor HP)
        <div className="relative">
          <Search
            size={16}
            className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            value={rawQuery}
            autoComplete="off"
            placeholder="Contoh: Ahmad atau 0812-3456-7890"
            className="pl-9"
            onChange={(e) => setRawQuery(e.target.value)}
            disabled={disabled}
          />
        </div>
      </label>

      {query && search.isFetching && (
        <p className="text-sm text-muted-foreground">Mencari peserta…</p>
      )}
      {query && search.error && (
        <p role="alert" className="text-sm text-destructive">
          {axiosErrorMessage(search.error)}
        </p>
      )}
      {query && !search.isFetching && !search.error && items.length === 0 && (
        <p className="text-sm text-muted-foreground">Tidak ada peserta yang cocok.</p>
      )}

      {query && items.length > 0 && (
        <ul className="grid gap-2">
          {items.map((candidate) => {
            const meta = statusMeta[candidate.status]
            const details = candidateDetails(candidate)
            const canReenter = candidate.status === 'checked_out' && Boolean(event.allow_reentry)
            const eligible = candidate.status === 'not_checked_in' || canReenter
            const canCheckOut = candidate.status === 'checked_in' && Boolean(onCheckOut)
            return (
              <li
                key={candidate.id}
                className="flex flex-wrap items-center justify-between gap-3 rounded-lg border p-3"
              >
                <div className="grid min-w-0 flex-1 gap-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="break-words font-semibold">{candidate.name}</span>
                    <Badge variant={meta.variant} appearance="light">
                      {meta.label}
                    </Badge>
                  </div>
                  {candidate.phone && (
                    <span className="text-sm text-muted-foreground">{candidate.phone}</span>
                  )}
                  {details.length > 0 && (
                    <span className="text-xs text-muted-foreground">{details.join(' · ')}</span>
                  )}
                  {candidate.checked_at && (
                    <span className="flex items-center gap-1 text-xs text-emerald-700">
                      <CheckCircle2 size={14} />
                      Masuk{' '}
                      {new Date(candidate.checked_at).toLocaleString('id-ID', {
                        timeZone: event.timezone,
                        dateStyle: 'medium',
                        timeStyle: 'short',
                      })}
                      {candidate.checked_in_gate ? ` (${candidate.checked_in_gate})` : ''}
                    </span>
                  )}
                  {candidate.checked_out_at && (
                    <span className="text-xs text-muted-foreground">
                      Check-out{' '}
                      {new Date(candidate.checked_out_at).toLocaleString('id-ID', {
                        timeZone: event.timezone,
                        dateStyle: 'medium',
                        timeStyle: 'short',
                      })}
                    </span>
                  )}
                </div>
                <div className="flex gap-2">
                  {eligible && (
                    <Button
                      type="button"
                      size="sm"
                      disabled={disabled}
                      onClick={() => onCheckIn(candidate.id)}
                    >
                      {canReenter ? 'Masuk kembali' : 'Check-in'}
                    </Button>
                  )}
                  {canCheckOut && onCheckOut && (
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      disabled={disabled}
                      onClick={() => onCheckOut(candidate.id)}
                    >
                      Check-out
                    </Button>
                  )}
                </div>
              </li>
            )
          })}
        </ul>
      )}
    </div>
  )
}
