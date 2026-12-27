import { useMutation, useQuery } from '@tanstack/react-query'
import { CheckCircle2, CircleAlert, RefreshCw, ScanLine } from 'lucide-react'
import { lazy, Suspense, useState } from 'react'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent, MealRedemptionRequest } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

const CameraScanner = lazy(() => import('@/components/events/CameraScanner'))

const METHOD_LABELS: Record<string, string> = {
  qr: 'QR',
  code: 'Kode',
  search: 'Cari',
}

export function MealRedemptionPanel({ event }: { event: ManagedEvent }) {
  const [camera, setCamera] = useState(false)
  const listQuery = useQuery(adminEventQueries.mealRedemptions(event.id, { limit: 25, offset: 0 }))
  const redeem = useMutation(adminEventQueries.redeemMeal(event.id))
  const manual = useTextForm({ code: '' }, ({ code }) => {
    if (code.trim()) submit({ code: code.trim() })
  })

  const { code } = manual.values
  const summary = listQuery.data?.summary
  const items = listQuery.data?.items ?? []
  const accepted = redeem.data?.result === 'redeemed'
  const StatusIcon = accepted ? CheckCircle2 : CircleAlert

  function submit(credential: MealRedemptionRequest['credential']) {
    setCamera(false)
    manual.reset()
    redeem.mutate({ credential })
  }

  return (
    <div className="grid gap-5">
      {summary && !summary.enabled && (
        <p className="rounded-lg border border-dashed bg-muted/30 p-4 text-sm text-muted-foreground">
          Penukaran konsumsi belum diaktifkan untuk acara ini. Aktifkan melalui menu{' '}
          <strong>Ubah</strong> agar panitia dapat memindai jatah konsumsi.
        </p>
      )}

      {summary && (
        <dl className="grid gap-3 sm:grid-cols-3">
          <div className="rounded-xl border bg-card p-4 shadow-xs">
            <dt className="text-xs text-muted-foreground">Sudah diambil</dt>
            <dd className="mt-1 text-2xl font-semibold text-teal-700 tabular-nums dark:text-teal-400">
              {summary.redeemed_portions.toLocaleString('id-ID')} porsi
            </dd>
            <p className="mt-1 text-xs text-muted-foreground">
              {summary.redeemed_recipients.toLocaleString('id-ID')} penerima
            </p>
          </div>
          <div className="rounded-xl border bg-card p-4 shadow-xs">
            <dt className="text-xs text-muted-foreground">Tersisa</dt>
            <dd className="mt-1 text-2xl font-semibold tabular-nums">
              {summary.remaining_portions.toLocaleString('id-ID')} porsi
            </dd>
            <p className="mt-1 text-xs text-muted-foreground">
              {summary.remaining_recipients.toLocaleString('id-ID')} penerima
            </p>
          </div>
          <div className="rounded-xl border bg-card p-4 shadow-xs">
            <dt className="text-xs text-muted-foreground">Total jatah aktif</dt>
            <dd className="mt-1 text-2xl font-semibold tabular-nums">
              {summary.total_entitled_portions.toLocaleString('id-ID')} porsi
            </dd>
            <p className="mt-1 text-xs text-muted-foreground">
              {summary.total_entitled_recipients.toLocaleString('id-ID')} penerima aktif
            </p>
          </div>
        </dl>
      )}

      <div aria-live="polite">
        {redeem.isPending && <p className="text-sm">Memproses penukaran konsumsi…</p>}
        {redeem.data && (
          <div
            className={
              accepted
                ? 'rounded-xl bg-emerald-50 p-4 text-emerald-950'
                : 'rounded-xl bg-amber-50 p-4 text-amber-950'
            }
          >
            <div className="flex items-center gap-2 text-base font-semibold">
              <StatusIcon size={20} />
              {accepted
                ? redeem.data.message || 'Penukaran konsumsi tercatat'
                : redeem.data.message || 'Jatah konsumsi sudah ditukar'}
            </div>
            <p className="mt-2 break-words text-lg font-bold">{redeem.data.name}</p>
            <p className="text-sm">
              {redeem.data.portions} porsi · Diambil pada{' '}
              {new Date(redeem.data.redeemed_at).toLocaleString('id-ID', {
                timeZone: event.timezone,
                dateStyle: 'medium',
                timeStyle: 'medium',
              })}
            </p>
            {redeem.data.redeemed_by_email && (
              <p className="mt-1 text-xs opacity-90">Petugas: {redeem.data.redeemed_by_email}</p>
            )}
          </div>
        )}
        {redeem.error && (
          <div role="alert" className="rounded-lg border border-destructive/40 p-4">
            <p className="text-sm text-destructive">{axiosErrorMessage(redeem.error)}</p>
          </div>
        )}
      </div>

      {camera ? (
        <Suspense fallback={<p className="text-sm">Menyiapkan kamera…</p>}>
          <CameraScanner
            onScan={(token: string) => submit({ token })}
            onClose={() => setCamera(false)}
          />
        </Suspense>
      ) : (
        <Button
          size="lg"
          disabled={redeem.isPending || summary?.enabled === false}
          onClick={() => {
            redeem.reset()
            setCamera(true)
          }}
        >
          <ScanLine />
          Pindai QR Konsumsi
        </Button>
      )}

      <form className="grid gap-2 border-t pt-4" onSubmit={manual.onSubmit}>
        <label className="grid gap-2 text-sm font-medium">
          Kode tiket manual
          <Input
            value={code}
            autoComplete="off"
            placeholder="12 karakter"
            className="font-mono uppercase tracking-wider placeholder:normal-case"
            onChange={(e) => {
              manual.setValue('code', e.target.value)
              if (!redeem.isIdle) redeem.reset()
            }}
            disabled={redeem.isPending || camera || summary?.enabled === false}
          />
        </label>
        <Button
          type="submit"
          variant="outline"
          disabled={!code.trim() || redeem.isPending || camera || summary?.enabled === false}
        >
          Tukar dengan kode
        </Button>
      </form>

      <section className="rounded-xl border bg-card p-4 shadow-xs">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h3 className="text-sm font-semibold">Riwayat penukaran terbaru</h3>
            <p className="mt-0.5 text-xs text-muted-foreground">
              Menampilkan {items.length} dari {listQuery.data?.total ?? 0} penukaran.
            </p>
          </div>
          <Button
            variant="outline"
            size="sm"
            disabled={listQuery.isFetching}
            onClick={() => listQuery.refetch()}
          >
            <RefreshCw className={listQuery.isFetching ? 'animate-spin' : ''} />
            Perbarui
          </Button>
        </div>

        {listQuery.error && (
          <p role="alert" className="mt-3 text-sm text-destructive">
            {axiosErrorMessage(listQuery.error)}
          </p>
        )}

        {listQuery.isPending && !listQuery.data && (
          <p role="status" className="mt-3 text-sm text-muted-foreground">
            Memuat riwayat penukaran…
          </p>
        )}

        {listQuery.data && items.length === 0 && (
          <p className="mt-3 text-sm text-muted-foreground">
            Belum ada jatah konsumsi yang ditukar.
          </p>
        )}

        {items.length > 0 && (
          <div className="mt-3 overflow-x-auto">
            <table className="w-full min-w-[30rem] border-collapse text-left text-sm">
              <thead>
                <tr className="border-b text-xs text-muted-foreground">
                  <th className="py-2 pr-3 font-medium">Peserta</th>
                  <th className="px-2 py-2 text-right font-medium">Porsi</th>
                  <th className="px-2 py-2 font-medium">Metode</th>
                  <th className="px-2 py-2 font-medium">Petugas</th>
                  <th className="py-2 pl-2 text-right font-medium">Waktu</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {items.map((item) => (
                  <tr key={item.id}>
                    <td className="py-2.5 pr-3 font-medium">
                      {item.attendee_name}
                      {item.session_title && (
                        <span className="block text-xs font-normal text-muted-foreground">
                          {item.session_title}
                        </span>
                      )}
                    </td>
                    <td className="px-2 py-2.5 text-right tabular-nums">{item.portions}</td>
                    <td className="px-2 py-2.5 text-xs">
                      {METHOD_LABELS[item.method] ?? item.method}
                    </td>
                    <td className="px-2 py-2.5 text-xs text-muted-foreground">
                      {item.redeemed_by_email || '—'}
                    </td>
                    <td className="py-2.5 pl-2 text-right text-xs text-muted-foreground tabular-nums">
                      {new Date(item.redeemed_at).toLocaleString('id-ID', {
                        timeZone: event.timezone,
                        dateStyle: 'short',
                        timeStyle: 'medium',
                      })}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  )
}
