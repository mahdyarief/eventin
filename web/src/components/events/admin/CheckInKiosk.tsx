import { useMutation } from '@tanstack/react-query'
import {
  CheckCircle2,
  CircleAlert,
  Maximize2,
  Minimize2,
  ScanLine,
  Volume2,
  VolumeX,
  X,
  XCircle,
} from 'lucide-react'
import { lazy, Suspense, useCallback, useEffect, useRef, useState } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { CheckInRequest, CheckInResult, ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { parseScanCredential, playCheckInTone } from '@/lib/keyboard-wedge'

const CameraScanner = lazy(() => import('@/components/events/CameraScanner'))

const AUTO_RESET_MS = 4000

interface CheckInKioskProps {
  event: ManagedEvent
  gate: string
  soundEnabled: boolean
  onToggleSound: () => void
  onClose: () => void
}

type KioskStatus = 'ready' | 'pending' | 'accepted' | 'warning' | 'error'

function resolveKioskStatus(
  isPending: boolean,
  data: CheckInResult | undefined,
  error: unknown,
): KioskStatus {
  if (isPending) return 'pending'
  if (error) return 'error'
  if (!data) return 'ready'
  return data.result === 'accepted' ? 'accepted' : 'warning'
}

const statusSurface: Record<KioskStatus, string> = {
  ready: 'border-border bg-card text-card-foreground',
  pending: 'border-border bg-muted text-foreground',
  accepted:
    'border-emerald-300 bg-emerald-50 text-emerald-950 dark:bg-emerald-950/60 dark:text-emerald-100',
  warning: 'border-amber-300 bg-amber-50 text-amber-950 dark:bg-amber-950/60 dark:text-amber-100',
  error: 'border-destructive/50 bg-destructive/10 text-destructive',
}

const statusIcon: Record<KioskStatus, typeof CheckCircle2> = {
  ready: ScanLine,
  pending: ScanLine,
  accepted: CheckCircle2,
  warning: CircleAlert,
  error: XCircle,
}

function resolveHeadline(status: KioskStatus, data: CheckInResult | undefined): string {
  switch (status) {
    case 'accepted':
      return data?.message || 'Check-in berhasil'
    case 'warning':
      return data?.message || 'Tiket sudah digunakan'
    case 'error':
      return 'Tiket tidak valid'
    case 'pending':
      return 'Memeriksa tiket…'
    case 'ready':
      return 'Siap memindai tiket'
  }
}

export default function CheckInKiosk({
  event,
  gate,
  soundEnabled,
  onToggleSound,
  onClose,
}: CheckInKioskProps) {
  const rootRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)
  const resetTimerRef = useRef<number | undefined>(undefined)
  const [scanText, setScanText] = useState('')
  const [camera, setCamera] = useState(false)
  const [isFullscreen, setIsFullscreen] = useState(false)
  const [lastUpdated, setLastUpdated] = useState<string>('')

  const focusScanner = useCallback(() => {
    if (camera) return
    inputRef.current?.focus({ preventScroll: true })
  }, [camera])

  const check = useMutation({
    ...adminEventQueries.checkIn(event.id),
    onSuccess: (res) => {
      setLastUpdated(res.checked_at)
      if (soundEnabled) {
        playCheckInTone(res.result === 'accepted' ? 'accepted' : 'warning')
      }
    },
    onError: () => {
      if (soundEnabled) playCheckInTone('error')
    },
  })

  const {
    data: checkData,
    error: checkError,
    isPending: checkPending,
    reset: resetCheck,
    mutate: mutateCheck,
  } = check

  const clearResult = useCallback(() => {
    window.clearTimeout(resetTimerRef.current)
    resetCheck()
    setScanText('')
    focusScanner()
  }, [resetCheck, focusScanner])

  const submitCredential = useCallback(
    (credential: CheckInRequest['credential']) => {
      if (checkPending) return
      window.clearTimeout(resetTimerRef.current)
      setCamera(false)
      setScanText('')
      mutateCheck({
        requestId: crypto.randomUUID?.(),
        credential,
        gate: gate.trim(),
      })
    },
    [checkPending, mutateCheck, gate],
  )

  useEffect(() => {
    focusScanner()
  }, [focusScanner])

  useEffect(() => {
    if (!checkData && !checkError) return
    resetTimerRef.current = window.setTimeout(() => {
      resetCheck()
      setScanText('')
      focusScanner()
    }, AUTO_RESET_MS)
    return () => window.clearTimeout(resetTimerRef.current)
  }, [checkData, checkError, resetCheck, focusScanner])

  useEffect(() => {
    function onFullscreenChange() {
      setIsFullscreen(Boolean(document.fullscreenElement))
    }
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape' && !document.fullscreenElement) {
        onClose()
      }
    }
    document.addEventListener('fullscreenchange', onFullscreenChange)
    window.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('fullscreenchange', onFullscreenChange)
      window.removeEventListener('keydown', onKeyDown)
    }
  }, [onClose])

  function toggleFullscreen() {
    if (!document.fullscreenElement) {
      void rootRef.current?.requestFullscreen?.().catch(() => {
        // Ignore if browser blocks fullscreen.
      })
      return
    }
    void document.exitFullscreen?.().catch(() => {
      // Ignore exit fullscreen failures.
    })
  }

  function handleFormSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const credential = parseScanCredential(scanText)
    setScanText('')
    if (!credential) {
      focusScanner()
      return
    }
    submitCredential(credential)
  }

  const status = resolveKioskStatus(checkPending, checkData, checkError)
  const StatusIcon = statusIcon[status]
  const headline = resolveHeadline(status, checkData)

  return (
    <div
      ref={rootRef}
      role="dialog"
      aria-modal="true"
      aria-label="Mode kios check-in mandiri"
      className="fixed inset-0 z-50 flex flex-col bg-background text-foreground"
      onClick={(e) => {
        if ((e.target as HTMLElement).closest('button, input, video')) return
        focusScanner()
      }}
    >
      <header className="flex flex-wrap items-center justify-between gap-3 border-b px-6 py-4">
        <div className="min-w-0">
          <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
            Mode Kios Mandiri
          </p>
          <h2 className="truncate text-xl font-bold sm:text-2xl">{event.title}</h2>
          <div className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            {gate.trim() && <Badge variant="secondary">Gerbang: {gate.trim()}</Badge>}
            <span>
              Hadir: <strong className="text-foreground">{event.checked_in}</strong> /{' '}
              {event.registered}
            </span>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant="outline"
            size="icon"
            aria-label={soundEnabled ? 'Matikan suara' : 'Aktifkan suara'}
            onClick={onToggleSound}
          >
            {soundEnabled ? <Volume2 /> : <VolumeX />}
          </Button>
          <Button
            type="button"
            variant="outline"
            size="icon"
            aria-label={isFullscreen ? 'Keluar layar penuh' : 'Layar penuh'}
            onClick={toggleFullscreen}
          >
            {isFullscreen ? <Minimize2 /> : <Maximize2 />}
          </Button>
          <Button type="button" variant="outline" onClick={onClose}>
            <X />
            Keluar Kios
          </Button>
        </div>
      </header>

      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col items-center justify-center gap-6 px-6 py-8">
        <form onSubmit={handleFormSubmit} className="sr-only">
          <input
            ref={inputRef}
            data-scanner-input="true"
            type="text"
            autoComplete="off"
            aria-label="Input pemindai barcode atau QR"
            value={scanText}
            onChange={(e) => setScanText(e.target.value)}
            disabled={check.isPending || camera}
          />
        </form>

        <section
          aria-live="polite"
          className={`grid w-full justify-items-center gap-4 rounded-2xl border-2 p-8 text-center shadow-sm transition-colors sm:p-12 ${statusSurface[status]}`}
        >
          <StatusIcon className="size-16 sm:size-20" aria-hidden="true" />
          <h3 className="text-2xl font-bold sm:text-4xl">{headline}</h3>

          {check.data && (
            <div className="grid gap-1">
              <p className="break-words text-xl font-semibold sm:text-3xl">{check.data.name}</p>
              <p className="text-sm opacity-90 sm:text-base">
                Masuk pada{' '}
                {new Date(check.data.checked_at || lastUpdated).toLocaleString('id-ID', {
                  timeZone: event.timezone,
                  dateStyle: 'medium',
                  timeStyle: 'medium',
                })}
              </p>
              {(check.data.gate || check.data.session_title) && (
                <p className="text-sm opacity-85">
                  {[
                    check.data.gate ? `Gerbang: ${check.data.gate}` : '',
                    check.data.session_title ? `Sesi: ${check.data.session_title}` : '',
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                </p>
              )}
            </div>
          )}

          {check.error && (
            <p role="alert" className="text-base font-medium sm:text-lg">
              {axiosErrorMessage(check.error)}
            </p>
          )}

          {status === 'ready' && (
            <p className="max-w-md text-sm text-muted-foreground sm:text-base">
              Arahkan QR atau barcode tiket ke pemindai USB/Bluetooth, atau aktifkan kamera.
            </p>
          )}

          {(status === 'accepted' || status === 'warning' || status === 'error') && (
            <div className="mt-2 grid justify-items-center gap-3">
              <p className="text-xs opacity-75 sm:text-sm">
                Kembali siap memindai otomatis dalam {AUTO_RESET_MS / 1000} detik…
              </p>
              <Button type="button" variant="outline" size="sm" onClick={clearResult}>
                Pindai berikutnya
              </Button>
            </div>
          )}
        </section>

        {camera ? (
          <div className="w-full max-w-md rounded-xl border bg-card p-4">
            <Suspense fallback={<p className="text-center text-sm">Menyiapkan kamera…</p>}>
              <CameraScanner
                onScan={(token: string) => submitCredential({ token })}
                onClose={() => {
                  setCamera(false)
                  focusScanner()
                }}
              />
            </Suspense>
          </div>
        ) : (
          <div className="flex flex-wrap justify-center gap-3">
            <Button
              type="button"
              size="lg"
              variant="outline"
              disabled={check.isPending}
              onClick={() => {
                clearResult()
                setCamera(true)
              }}
            >
              <ScanLine />
              Gunakan Kamera QR
            </Button>
          </div>
        )}
      </main>
    </div>
  )
}
