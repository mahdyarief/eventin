import { useQuery } from '@tanstack/react-query'
import { RefreshCw } from 'lucide-react'
import { useState } from 'react'

import { MealRedemptionPanel } from '@/components/events/admin/MealRedemptionPanel'
import { Button } from '@/components/ui/button'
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
    <section className="rounded-xl border bg-card p-4 shadow-xs">
      <h3 className="text-sm font-semibold">Rekap per sesi</h3>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Kebutuhan porsi konsumsi aktif dan batal untuk setiap sesi.
      </p>
      {sessions.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada data sesi atau pendaftar.</p>
      ) : (
        <div className="mt-3 overflow-x-auto">
          <table className="w-full min-w-[30rem] border-collapse text-left text-sm">
            <thead>
              <tr className="border-b text-xs text-muted-foreground">
                <th className="py-2 pr-3 font-medium">Sesi</th>
                <th className="px-2 py-2 text-right font-medium">Peserta aktif</th>
                <th className="px-2 py-2 text-right font-medium">Penerima</th>
                <th className="px-2 py-2 text-right font-medium">Porsi aktif</th>
                <th className="py-2 pl-2 text-right font-medium">Porsi batal</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {sessions.map((session) => (
                <tr key={session.session_id ?? 'unassigned'}>
                  <td className="py-2.5 pr-3 font-medium">{sessionLabel(session)}</td>
                  <td className="px-2 py-2.5 text-right tabular-nums">
                    {session.active_registrations.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right tabular-nums">
                    {session.active_recipients.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right font-medium text-teal-700 tabular-nums dark:text-teal-400">
                    {session.total_portions.toLocaleString('id-ID')}
                  </td>
                  <td className="py-2.5 pl-2 text-right text-muted-foreground tabular-nums">
                    {session.cancelled_portions.toLocaleString('id-ID')}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

function AreaConsumptionTable({ areas }: { areas: ConsumptionAreaStat[] }) {
  return (
    <section className="rounded-xl border bg-card p-4 shadow-xs">
      <h3 className="text-sm font-semibold">Rekap per area</h3>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Distribusi kebutuhan konsumsi untuk area ikhwan, akhwat, atau umum.
      </p>
      {areas.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada data pendaftar.</p>
      ) : (
        <div className="mt-3 overflow-x-auto">
          <table className="w-full min-w-[30rem] border-collapse text-left text-sm">
            <thead>
              <tr className="border-b text-xs text-muted-foreground">
                <th className="py-2 pr-3 font-medium">Area</th>
                <th className="px-2 py-2 text-right font-medium">Peserta aktif</th>
                <th className="px-2 py-2 text-right font-medium">Penerima</th>
                <th className="px-2 py-2 text-right font-medium">Porsi aktif</th>
                <th className="py-2 pl-2 text-right font-medium">Porsi batal</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {areas.map((item) => (
                <tr key={item.area || 'unassigned'}>
                  <td className="py-2.5 pr-3 font-medium">{areaLabel(item.area)}</td>
                  <td className="px-2 py-2.5 text-right tabular-nums">
                    {item.active_registrations.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right tabular-nums">
                    {item.active_recipients.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right font-medium text-teal-700 tabular-nums dark:text-teal-400">
                    {item.total_portions.toLocaleString('id-ID')}
                  </td>
                  <td className="py-2.5 pl-2 text-right text-muted-foreground tabular-nums">
                    {item.cancelled_portions.toLocaleString('id-ID')}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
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
      <div className="flex flex-wrap gap-2" role="tablist" aria-label="Menu konsumsi">
        <Button
          type="button"
          role="tab"
          aria-selected={tab === 'summary'}
          variant={tab === 'summary' ? 'primary' : 'outline'}
          size="sm"
          onClick={() => setTab('summary')}
        >
          Rekap Jatah
        </Button>
        <Button
          type="button"
          role="tab"
          aria-selected={tab === 'redeem'}
          variant={tab === 'redeem' ? 'primary' : 'outline'}
          size="sm"
          onClick={() => setTab('redeem')}
        >
          Penukaran QR
        </Button>
      </div>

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
                  <dd className="mt-1 text-2xl font-semibold text-teal-700 tabular-nums dark:text-teal-400">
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
