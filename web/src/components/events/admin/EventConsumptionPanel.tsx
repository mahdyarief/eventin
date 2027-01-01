import { useQuery } from '@tanstack/react-query'
import { RefreshCw } from 'lucide-react'
import { useState } from 'react'

import { FilterButtons } from '@/components/block/common/filter-buttons'
import { MealRedemptionPanel } from '@/components/events/admin/MealRedemptionPanel'
import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type {
  ConsumptionAreaStat,
  ConsumptionSessionStat,
  ManagedEvent,
} from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

const AREA_LABELS: Record<string, string> = {
  ikhwan: 'Ikhwan',
  akhwat: 'Akhwat',
}

function areaLabel(area: string) {
  return AREA_LABELS[area] ?? 'Tanpa area / Umum'
}

function sessionLabel(session: ConsumptionSessionStat) {
  if (!session.session_id) return 'Tanpa sesi / Umum'
  return session.title || 'Sesi tanpa nama'
}

function SessionConsumptionTable({ sessions }: { sessions: ConsumptionSessionStat[] }) {
  return (
    <section>
      <h2 className="text-sm font-semibold">Rekap per sesi</h2>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Kebutuhan porsi konsumsi aktif dan batal untuk setiap sesi.
      </p>
      {sessions.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada data sesi atau pendaftar.</p>
      ) : (
        <Table containerClassName="mt-3" className="min-w-[30rem]">
          <TableHeader>
            <TableRow>
              <TableHead>Sesi</TableHead>
              <TableHead className="text-right">Peserta aktif</TableHead>
              <TableHead className="text-right">Penerima</TableHead>
              <TableHead className="text-right">Porsi aktif</TableHead>
              <TableHead className="text-right">Porsi batal</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {sessions.map((session) => (
              <TableRow key={session.session_id ?? 'unassigned'}>
                <TableCell className="min-w-48 font-medium">{sessionLabel(session)}</TableCell>
                <TableCell className="text-right tabular-nums">
                  {session.active_registrations.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {session.active_recipients.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right font-medium text-success tabular-nums">
                  {session.total_portions.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-muted-foreground tabular-nums">
                  {session.cancelled_portions.toLocaleString('id-ID')}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </section>
  )
}

function AreaConsumptionTable({ areas }: { areas: ConsumptionAreaStat[] }) {
  return (
    <section>
      <h2 className="text-sm font-semibold">Rekap per area</h2>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Distribusi kebutuhan konsumsi untuk area ikhwan, akhwat, atau umum.
      </p>
      {areas.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada data pendaftar.</p>
      ) : (
        <Table containerClassName="mt-3" className="min-w-[30rem]">
          <TableHeader>
            <TableRow>
              <TableHead>Area</TableHead>
              <TableHead className="text-right">Peserta aktif</TableHead>
              <TableHead className="text-right">Penerima</TableHead>
              <TableHead className="text-right">Porsi aktif</TableHead>
              <TableHead className="text-right">Porsi batal</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {areas.map((item) => (
              <TableRow key={item.area || 'unassigned'}>
                <TableCell className="font-medium">{areaLabel(item.area)}</TableCell>
                <TableCell className="text-right tabular-nums">
                  {item.active_registrations.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {item.active_recipients.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right font-medium text-success tabular-nums">
                  {item.total_portions.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-muted-foreground tabular-nums">
                  {item.cancelled_portions.toLocaleString('id-ID')}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </section>
  )
}

type ConsumptionTab = 'summary' | 'redeem'

export function EventConsumptionPanel({ event }: { event: ManagedEvent }) {
  const [tab, setTab] = useState<ConsumptionTab>('summary')
  const query = useQuery(adminEventQueries.consumption(event.id))
  const summary = query.data
  const lastUpdated = summary?.generated_at
    ? new Date(summary.generated_at).toLocaleString('id-ID', {
        timeZone: event.timezone,
        dateStyle: 'medium',
        timeStyle: 'medium',
      })
    : null

  return (
    <div className="grid gap-5 px-5 pb-6">
      <FilterButtons
        label="Menu konsumsi"
        active={tab}
        onSelect={setTab}
        items={[
          ['summary', 'Rekap Jatah'],
          ['redeem', 'Penukaran QR'],
        ]}
      />

      {tab === 'redeem' && <MealRedemptionPanel event={event} />}

      {tab === 'summary' && (
        <>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="text-xs text-muted-foreground">
              {summary && (
                <span>
                  Sumber:{' '}
                  {summary.source === 'form_field'
                    ? `Kolom formulir "${summary.field_key}"`
                    : `Default (${summary.portions_per_person} porsi/orang)`}
                  {summary.note ? ` · ${summary.note}` : ''}
                </span>
              )}
              {lastUpdated && <span className="block">Diperbarui {lastUpdated}</span>}
            </div>
            <Button
              variant="outline"
              size="sm"
              disabled={query.isFetching}
              onClick={() => query.refetch()}
            >
              <RefreshCw className={query.isFetching ? 'animate-spin' : ''} />
              Perbarui
            </Button>
          </div>

          {query.error && (
            <p
              role="alert"
              className="rounded-lg border border-destructive p-4 text-sm text-destructive"
            >
              {axiosErrorMessage(query.error)}
            </p>
          )}

          {query.isPending && !summary && (
            <p role="status" className="text-sm text-muted-foreground">
              Memuat rekap konsumsi…
            </p>
          )}

          {summary && !summary.enabled && (
            <p className="rounded-lg border border-dashed bg-muted/30 p-4 text-sm text-muted-foreground">
              Perhitungan konsumsi belum diaktifkan untuk acara ini. Aktifkan melalui menu{' '}
              <strong>Ubah</strong> agar jumlah porsi dihitung otomatis dari pendaftaran aktif.
            </p>
          )}

          {summary && (
            <>
              <dl className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                <div className="rounded-xl border bg-card p-4 shadow-xs">
                  <dt className="text-xs text-muted-foreground">Total porsi aktif</dt>
                  <dd className="mt-1 text-2xl font-semibold text-success tabular-nums">
                    {summary.total_portions.toLocaleString('id-ID')}
                  </dd>
                  <p className="mt-1 text-xs text-muted-foreground">
                    Dari {summary.active_registrations.toLocaleString('id-ID')} peserta aktif
                  </p>
                </div>
                <div className="rounded-xl border bg-card p-4 shadow-xs">
                  <dt className="text-xs text-muted-foreground">Penerima konsumsi</dt>
                  <dd className="mt-1 text-2xl font-semibold tabular-nums">
                    {summary.active_recipients.toLocaleString('id-ID')}
                  </dd>
                  <p className="mt-1 text-xs text-muted-foreground">
                    {summary.family_registrations.toLocaleString('id-ID')} dari pendaftaran keluarga
                  </p>
                </div>
                <div className="rounded-xl border bg-card p-4 shadow-xs">
                  <dt className="text-xs text-muted-foreground">Porsi dibatalkan</dt>
                  <dd className="mt-1 text-2xl font-semibold text-muted-foreground tabular-nums">
                    {summary.cancelled_portions.toLocaleString('id-ID')}
                  </dd>
                  <p className="mt-1 text-xs text-muted-foreground">
                    {summary.cancelled_registrations.toLocaleString('id-ID')} pendaftaran batal
                  </p>
                </div>
                <div className="rounded-xl border bg-card p-4 shadow-xs">
                  <dt className="text-xs text-muted-foreground">Menunggu persetujuan</dt>
                  <dd className="mt-1 text-2xl font-semibold tabular-nums">
                    {summary.pending_registrations.toLocaleString('id-ID')}
                  </dd>
                  <p className="mt-1 text-xs text-muted-foreground">Belum masuk hitungan aktif</p>
                </div>
              </dl>

              <SessionConsumptionTable sessions={summary.by_session} />
              <AreaConsumptionTable areas={summary.by_area} />
            </>
          )}
        </>
      )}
    </div>
  )
}
