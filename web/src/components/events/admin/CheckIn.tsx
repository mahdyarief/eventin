import { useMutation, useQuery } from '@tanstack/react-query'
import {
  CheckCircle2,
  CircleAlert,
  IdCard,
  Maximize2,
  RefreshCw,
  ScanLine,
  Volume2,
  VolumeX,
} from 'lucide-react'
import { lazy, Suspense, useState } from 'react'

import { toast } from 'sonner'

import { Badge, BadgeDot } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useBadgePrint } from '@/hooks/use-badge-print'
import { useKeyboardWedge } from '@/hooks/use-keyboard-wedge'
import { useOfflineCheckInQueue } from '@/hooks/use-offline-checkin-queue'
import { useOfflineManifest } from '@/hooks/use-offline-manifest'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent, CheckInRequest } from '@/lib/api/models/admin-event'
import { queries } from '@/lib/api/queries'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { playCheckInTone } from '@/lib/keyboard-wedge'
import { createScanId, isRetryableNetworkError } from '@/lib/offline-checkin-queue'
import type { OfflineValidationResult } from '@/lib/offline-manifest'
import CheckInAuditPanel from './CheckInAuditPanel'
import CheckInKiosk from './CheckInKiosk'
import CheckInSearch from './CheckInSearch'
import OfflineCheckInPanel from './OfflineCheckInPanel'
import ScanLogsPanel from './ScanLogsPanel'

const CameraScanner = lazy(() => import('@/components/events/CameraScanner'))

type CheckInTab = 'scan' | 'logs' | 'audit'

const OFFLINE_REJECTIONS: Record<Exclude<OfflineValidationResult, 'valid'>, string> = {
  already_checked_in: 'Data offline: tiket ini sudah tercatat hadir.',
  revoked: 'Data offline: tiket ini sudah dicabut atau dibatalkan.',
  not_found: 'Data offline: tiket tidak ditemukan. Unduh ulang data offline saat online.',
}

function scannedValue(credential: CheckInRequest['credential']): string | null {
  if ('code' in credential) return credential.code
  if ('token' in credential) return credential.token
  return null
}

export default function CheckIn({ event }: { event: ManagedEvent }) {
  const [tab, setTab] = useState<CheckInTab>('scan')
  const [camera, setCamera] = useState(false)
  const [kiosk, setKiosk] = useState(false)
  const [soundEnabled, setSoundEnabled] = useState(true)
  const [gate, setGate] = useState(event.gate)
  const manual = useTextForm({ code: '' }, ({ code }) => {
    if (code.trim()) verify({ code: code.trim() })
  })
  const { code } = manual.values
  function playTone(tone: 'accepted' | 'warning' | 'error') {
    if (soundEnabled) playCheckInTone(tone)
  }

  const profile = useQuery(queries.auth.profile())
  const offlineQueue = useOfflineCheckInQueue(event.id, profile.data?.data.id)
  const offlineManifest = useOfflineManifest(event.id, profile.data?.data.id)
  const check = useMutation({
    ...adminEventQueries.checkIn(event.id),
    onSuccess: (res) => {
      playTone(res.result === 'accepted' ? 'accepted' : 'warning')
    },
    onError: (error, variables) => {
      if (!isRetryableNetworkError(error)) {
        playTone('error')
        return
      }
      void enqueueChecked(variables.requestId, variables.credential, variables.gate ?? '', {
        queued: 'Koneksi terputus. Scan disimpan di antrean offline.',
        failed:
          'Koneksi terputus dan antrean offline gagal disimpan di perangkat ini. Jangan tutup halaman ini sebelum koneksi pulih.',
      })
    },
  })
  const checkOut = useMutation(adminEventQueries.checkOut(event.id))
  const badges = useBadgePrint(event.id, event.slug)
  const accepted = check.data?.result === 'accepted'
  const StatusIcon = accepted ? CheckCircle2 : CircleAlert

  function queueOffline(
    requestId: string,
    credential: CheckInRequest['credential'],
    gateName: string,
  ) {
    check.reset()
    void enqueueChecked(requestId, credential, gateName, {
      queued: 'Mode offline: scan disimpan sementara dan akan disinkronkan otomatis.',
      failed:
        'Mode offline: scan gagal disimpan di penyimpanan lokal perangkat. Jangan tutup halaman ini sebelum koneksi pulih.',
    })
  }

  // Checks the scan against the cached manifest (when one was downloaded)
  // before queueing it; the server still decides when the queue syncs.
  async function enqueueChecked(
    requestId: string | undefined,
    credential: CheckInRequest['credential'],
    gateName: string,
    messages: { queued: string; failed: string },
  ) {
    const value = scannedValue(credential)
    const validation = value === null ? null : await offlineManifest.validate(value)
    if (validation && validation.result !== 'valid') {
      toast.error(OFFLINE_REJECTIONS[validation.result])
      playTone(validation.result === 'already_checked_in' ? 'warning' : 'error')
      return
    }
    const queued = offlineQueue.enqueue({ id: requestId, credential, gate: gateName })
    if (!queued.persisted) {
      toast.error(messages.failed)
      playTone('error')
      return
    }
    if (validation) offlineManifest.markCheckedIn(validation)
    const holder = validation?.ticket?.initials ? ` (${validation.ticket.initials})` : ''
    toast.warning(messages.queued + holder)
    playTone('warning')
  }

  function verify(credential: CheckInRequest['credential']) {
    const requestId = createScanId()
    const cleanGate = gate.trim()
    setCamera(false)
    manual.reset()
    if (!offlineQueue.isOnline) {
      queueOffline(requestId, credential, cleanGate)
      return
    }
    check.mutate({ requestId, credential, gate: cleanGate })
  }

  useKeyboardWedge({
    enabled: tab === 'scan' && !camera && !kiosk && !check.isPending,
    onScan: (credential) => verify(credential),
  })

  function handleCheckOut(registration_id: string) {
    checkOut.mutate(
      { registration_id, gate: gate.trim() },
      {
        onSuccess: (res) => toast.success(`${res.name} berhasil check-out`),
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }
  function handleTabChange(value: string) {
    const next = value as CheckInTab
    if (next !== 'scan') setCamera(false)
    setTab(next)
  }

  return (
    <div className="grid gap-4 px-5 pb-6">
      {kiosk && (
        <CheckInKiosk
          event={event}
          gate={gate}
          soundEnabled={soundEnabled}
          onToggleSound={() => setSoundEnabled((prev) => !prev)}
          onClose={() => setKiosk(false)}
        />
      )}
      <Tabs value={tab} onValueChange={handleTabChange} className="gap-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <TabsList aria-label="Menu check-in">
            <TabsTrigger value="scan">Pindai &amp; Cari</TabsTrigger>
            <TabsTrigger value="logs">Riwayat Scan</TabsTrigger>
            <TabsTrigger value="audit">Audit</TabsTrigger>
          </TabsList>
          <div className="flex items-center gap-2">
            <Badge
              role="status"
              aria-live="polite"
              variant={offlineQueue.isOnline ? 'success' : 'warning'}
              appearance="outline"
              shape="circle"
              size="lg"
              title={
                offlineQueue.isOnline
                  ? 'Terhubung ke server'
                  : 'Mode offline — scan disimpan sementara & disinkronkan otomatis saat terhubung'
              }
            >
              {offlineQueue.isOnline && offlineQueue.isSyncing ? (
                <RefreshCw className="size-3 animate-spin" />
              ) : (
                <BadgeDot />
              )}
              {offlineQueue.isOnline ? 'Online' : 'Offline'}
            </Badge>
            {tab === 'scan' && (
              <>
                <Button
                  type="button"
                  variant="outline"
                  size="icon"
                  aria-label={
                    soundEnabled ? 'Matikan suara umpan balik' : 'Aktifkan suara umpan balik'
                  }
                  onClick={() => setSoundEnabled((prev) => !prev)}
                >
                  {soundEnabled ? <Volume2 /> : <VolumeX />}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    setCamera(false)
                    setKiosk(true)
                  }}
                >
                  <Maximize2 />
                  Mode Kios
                </Button>
              </>
            )}
          </div>
        </div>

        <TabsContent value="logs">
          <ScanLogsPanel event={event} />
        </TabsContent>

        <TabsContent value="audit">
          <CheckInAuditPanel event={event} />
        </TabsContent>

        <TabsContent value="scan" className="grid gap-4">
          <OfflineCheckInPanel
            timezone={event.timezone}
            isOnline={offlineQueue.isOnline}
            isSyncing={offlineQueue.isSyncing}
            items={offlineQueue.items}
            summary={offlineQueue.summary}
            onSyncNow={() => void offlineQueue.syncNow()}
            onRetryItem={offlineQueue.retryItem}
            onDismissItem={offlineQueue.dismissItem}
            onClearSynced={offlineQueue.clearSynced}
            onClearConflicts={offlineQueue.clearConflicts}
            manifestTicketCount={offlineManifest.ticketCount}
            manifestGeneratedAt={offlineManifest.generatedAt}
            isDownloadingManifest={offlineManifest.isDownloading}
            onDownloadManifest={offlineManifest.download}
          />
          <div className="grid items-start gap-4 lg:grid-cols-2">
            <section className="grid gap-4 rounded-xl border bg-card p-4">
              <label className="grid gap-2 text-sm font-medium">
                Gerbang
                <Input
                  value={gate}
                  onChange={(e) => setGate(e.target.value)}
                  placeholder="Opsional"
                  disabled={check.isPending || camera}
                />
              </label>
              {camera ? (
                <Suspense
                  fallback={<p className="text-sm text-muted-foreground">Menyiapkan kamera…</p>}
                >
                  <CameraScanner
                    onScan={(token: string) => verify({ token })}
                    onClose={() => setCamera(false)}
                  />
                </Suspense>
              ) : (
                <div className="flex flex-col items-center justify-center gap-3 rounded-xl border-2 border-dashed border-muted-foreground/30 bg-muted/30 px-4 py-8 text-center">
                  <div className="flex size-12 items-center justify-center rounded-full bg-background text-muted-foreground shadow-xs">
                    <ScanLine className="size-6" />
                  </div>
                  <Button
                    disabled={check.isPending}
                    onClick={() => {
                      check.reset()
                      setCamera(true)
                    }}
                  >
                    <ScanLine />
                    Pindai QR
                  </Button>
                  <p className="max-w-xs text-xs text-muted-foreground">
                    Pemindai barcode/QR USB &amp; Bluetooth aktif otomatis di luar kolom input
                    manual.
                  </p>
                </div>
              )}
              <div aria-live="polite">
                {check.isPending && (
                  <p className="text-sm text-muted-foreground">Memeriksa tiket…</p>
                )}
                {check.data && (
                  <div
                    className={
                      accepted
                        ? 'rounded-xl bg-emerald-50 p-4 text-emerald-950 dark:bg-emerald-950/40 dark:text-emerald-100'
                        : 'rounded-xl bg-amber-50 p-4 text-amber-950 dark:bg-amber-950/40 dark:text-amber-100'
                    }
                  >
                    <div className="flex items-center gap-2 text-base font-semibold">
                      <StatusIcon size={20} />
                      {accepted
                        ? check.data.message || 'Check-in berhasil'
                        : check.data.message || 'Tiket sudah digunakan'}
                    </div>
                    <p className="mt-2 break-words text-xl font-bold">{check.data.name}</p>
                    <p className="text-sm">
                      Masuk pada{' '}
                      {new Date(check.data.checked_at).toLocaleString('id-ID', {
                        timeZone: event.timezone,
                        dateStyle: 'medium',
                        timeStyle: 'medium',
                      })}
                    </p>
                    {(check.data.gate || check.data.session_title) && (
                      <p className="mt-1 text-sm opacity-90">
                        {[
                          check.data.gate ? `Gerbang: ${check.data.gate}` : '',
                          check.data.session_title ? `Sesi: ${check.data.session_title}` : '',
                        ]
                          .filter(Boolean)
                          .join(' · ')}
                      </p>
                    )}
                    {check.data.registration_id && (
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        className="mt-3 bg-white/80 hover:bg-white dark:bg-background/80 dark:hover:bg-background"
                        disabled={badges.printingId === check.data.registration_id}
                        onClick={() =>
                          badges.printOne(check.data.registration_id!, check.data.name)
                        }
                      >
                        <IdCard />
                        Cetak Tanda Nama
                      </Button>
                    )}
                  </div>
                )}
                {check.error && (
                  <div
                    role="alert"
                    className="grid gap-3 rounded-lg border border-destructive/40 p-4"
                  >
                    <p className="text-sm text-destructive">{axiosErrorMessage(check.error)}</p>
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() => check.mutate(check.variables)}
                    >
                      Periksa ulang tiket ini
                    </Button>
                  </div>
                )}
              </div>
            </section>

            <section className="grid gap-4 rounded-xl border bg-card p-4">
              <form className="grid gap-2" onSubmit={manual.onSubmit}>
                <label htmlFor="manual-ticket-code" className="text-sm font-medium">
                  Kode tiket manual
                </label>
                <div className="flex items-center gap-2">
                  <Input
                    id="manual-ticket-code"
                    value={code}
                    autoComplete="off"
                    placeholder="12 karakter"
                    className="flex-1 font-mono uppercase tracking-wider placeholder:normal-case"
                    onChange={(e) => {
                      manual.setValue('code', e.target.value)
                      if (!check.isIdle) check.reset()
                    }}
                    disabled={check.isPending || camera}
                  />
                  <Button
                    type="submit"
                    className="shrink-0"
                    disabled={!code.trim() || check.isPending || camera}
                  >
                    Check-in
                  </Button>
                </div>
              </form>
              <div className="border-t pt-4">
                <CheckInSearch
                  event={event}
                  disabled={check.isPending || checkOut.isPending || camera}
                  onCheckIn={(registration_id) => verify({ registration_id })}
                  onCheckOut={handleCheckOut}
                />
              </div>
            </section>
          </div>
        </TabsContent>
      </Tabs>
    </div>
  )
}
