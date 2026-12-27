import { useMutation, useQuery } from '@tanstack/react-query'
import {
  CheckCircle2,
  CircleAlert,
  IdCard,
  Maximize2,
  ScanLine,
  Volume2,
  VolumeX,
} from 'lucide-react'
import { lazy, Suspense, useState } from 'react'

import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useBadgePrint } from '@/hooks/use-badge-print'
import { useKeyboardWedge } from '@/hooks/use-keyboard-wedge'
import { useOfflineCheckInQueue } from '@/hooks/use-offline-checkin-queue'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent, CheckInRequest } from '@/lib/api/models/admin-event'
import { queries } from '@/lib/api/queries'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { playCheckInTone } from '@/lib/keyboard-wedge'
import { createScanId, isRetryableNetworkError } from '@/lib/offline-checkin-queue'
import CheckInAuditPanel from './CheckInAuditPanel'
import CheckInKiosk from './CheckInKiosk'
import CheckInSearch from './CheckInSearch'
import OfflineCheckInPanel from './OfflineCheckInPanel'
import ScanLogsPanel from './ScanLogsPanel'

const CameraScanner = lazy(() => import('@/components/events/CameraScanner'))

type CheckInTab = 'scan' | 'logs' | 'audit'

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
      const queued = offlineQueue.enqueue({
        id: variables.requestId,
        credential: variables.credential,
        gate: variables.gate,
      })
      if (queued.persisted) {
        toast.warning('Koneksi terputus. Scan disimpan di antrean offline.')
        playTone('warning')
      } else {
        toast.error(
          'Koneksi terputus dan antrean offline gagal disimpan di perangkat ini. Jangan tutup halaman ini sebelum koneksi pulih.',
        )
        playTone('error')
      }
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
    const queued = offlineQueue.enqueue({ id: requestId, credential, gate: gateName })
    if (queued.persisted) {
      toast.info('Mode offline: scan disimpan sementara dan akan disinkronkan otomatis.')
      playTone('warning')
    } else {
      toast.error(
        'Mode offline: scan gagal disimpan di penyimpanan lokal perangkat. Jangan tutup halaman ini sebelum koneksi pulih.',
      )
      playTone('error')
    }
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
  return (
    <div className="grid gap-5 px-5 pb-6">
      {kiosk && (
        <CheckInKiosk
          event={event}
          gate={gate}
          soundEnabled={soundEnabled}
          onToggleSound={() => setSoundEnabled((prev) => !prev)}
          onClose={() => setKiosk(false)}
        />
      )}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap gap-2" role="tablist" aria-label="Menu check-in">
          <Button
            type="button"
            role="tab"
            aria-selected={tab === 'scan'}
            variant={tab === 'scan' ? 'primary' : 'outline'}
            size="sm"
            onClick={() => setTab('scan')}
          >
            Pindai &amp; Cari
          </Button>
          <Button
            type="button"
            role="tab"
            aria-selected={tab === 'logs'}
            variant={tab === 'logs' ? 'primary' : 'outline'}
            size="sm"
            onClick={() => {
              setCamera(false)
              setTab('logs')
            }}
          >
            Riwayat Scan
          </Button>
          <Button
            type="button"
            role="tab"
            aria-selected={tab === 'audit'}
            variant={tab === 'audit' ? 'primary' : 'outline'}
            size="sm"
            onClick={() => {
              setCamera(false)
              setTab('audit')
            }}
          >
            Audit
          </Button>
        </div>
        {tab === 'scan' && (
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="icon"
              aria-label={soundEnabled ? 'Matikan suara umpan balik' : 'Aktifkan suara umpan balik'}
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
          </div>
        )}
      </div>
      {tab === 'logs' && <ScanLogsPanel event={event} />}
      {tab === 'audit' && <CheckInAuditPanel event={event} />}
      {tab === 'scan' && (
        <>
          <div className="flex justify-between gap-2 rounded-lg bg-muted px-4 py-3">
            <span>Sudah hadir</span>
            <strong>
              {event.checked_in} dari {event.registered} peserta
            </strong>
          </div>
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
          />
          <label className="grid gap-2 font-medium">
            Gerbang
            <Input
              value={gate}
              onChange={(e) => setGate(e.target.value)}
              placeholder="Opsional"
              disabled={check.isPending || camera}
            />
          </label>
          <div aria-live="polite">
            {check.isPending && <p>Memeriksa tiket…</p>}
            {check.data && (
              <div
                className={
                  accepted
                    ? 'rounded-xl bg-emerald-50 p-5 text-emerald-950'
                    : 'rounded-xl bg-amber-50 p-5 text-amber-950'
                }
              >
                <div className="flex items-center gap-2 text-base font-semibold">
                  <StatusIcon size={20} />
                  {accepted
                    ? check.data.message || 'Check-in berhasil'
                    : check.data.message || 'Tiket sudah digunakan'}
                </div>
                <p className="mt-2 break-words text-xl font-bold">{check.data.name}</p>
                <p>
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
                    className="mt-3 bg-white/80 hover:bg-white"
                    disabled={badges.printingId === check.data.registration_id}
                    onClick={() => badges.printOne(check.data.registration_id!, check.data.name)}
                  >
                    <IdCard />
                    Cetak Tanda Nama
                  </Button>
                )}
              </div>
            )}
            {check.error && (
              <div role="alert" className="grid gap-3 rounded-lg border border-destructive/40 p-4">
                <p className="text-destructive">{axiosErrorMessage(check.error)}</p>
                <Button variant="outline" onClick={() => check.mutate(check.variables)}>
                  Periksa ulang tiket ini
                </Button>
              </div>
            )}
          </div>
          {camera ? (
            <Suspense fallback={<p>Menyiapkan kamera…</p>}>
              <CameraScanner
                onScan={(token: string) => verify({ token })}
                onClose={() => setCamera(false)}
              />
            </Suspense>
          ) : (
            <Button
              disabled={check.isPending}
              size="lg"
              onClick={() => {
                check.reset()
                setCamera(true)
              }}
            >
              <ScanLine />
              Pindai QR
            </Button>
          )}
          <p className="text-xs text-muted-foreground">
            Pemindai barcode/QR USB &amp; Bluetooth aktif otomatis di luar kolom input manual.
          </p>
          <CheckInSearch
            event={event}
            disabled={check.isPending || checkOut.isPending || camera}
            onCheckIn={(registration_id) => verify({ registration_id })}
            onCheckOut={handleCheckOut}
          />
          <form className="grid gap-2 border-t pt-5" onSubmit={manual.onSubmit}>
            <label className="grid gap-2 font-medium">
              Kode tiket manual
              <Input
                value={code}
                autoComplete="off"
                placeholder="12 karakter"
                className="font-mono uppercase tracking-wider placeholder:normal-case"
                onChange={(e) => {
                  manual.setValue('code', e.target.value)
                  if (!check.isIdle) check.reset()
                }}
                disabled={check.isPending || camera}
              />
            </label>
            <Button
              type="submit"
              variant="outline"
              disabled={!code.trim() || check.isPending || camera}
            >
              Check-in dengan kode
            </Button>
          </form>
        </>
      )}
    </div>
  )
}
