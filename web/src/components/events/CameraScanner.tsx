import { useEffect, useRef, useState } from 'react'
import { Button } from '@/components/ui/button'

interface ScannerProps {
  onScan: (token: string) => void
  onClose: () => void
}

type Detector = new (options: { formats: string[] }) => {
  detect: (video: HTMLVideoElement) => Promise<Array<{ rawValue: string }>>
}

export default function CameraScanner({ onScan, onClose }: ScannerProps) {
  const video = useRef<HTMLVideoElement>(null)
  const [error, setError] = useState('')
  const accept = useRef(onScan)
  useEffect(() => {
    accept.current = onScan
  }, [onScan])

  useEffect(() => {
    const element = video.current!
    let stream: MediaStream | undefined
    let timer: number | undefined
    let stopped = false

    function stop() {
      stopped = true
      window.clearTimeout(timer)
      stream?.getTracks().forEach((track) => track.stop())
      element.srcObject = null
    }

    async function start() {
      const { BarcodeDetector } = window as Window & { BarcodeDetector?: Detector }
      if (!BarcodeDetector || !navigator.mediaDevices?.getUserMedia) {
        throw new Error(
          'Pemindai tidak tersedia. Gunakan Chrome Android melalui HTTPS atau masukkan kode tiket.',
        )
      }
      const reader = new BarcodeDetector({ formats: ['qr_code'] })
      stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: { ideal: 'environment' } },
        audio: false,
      })
      if (stopped) return stop()
      element.srcObject = stream
      await element.play()
      while (!stopped) {
        const [barcode] = await reader.detect(element)
        if (stopped) return
        if (barcode?.rawValue) {
          stop()
          accept.current(barcode.rawValue)
          return
        }
        await new Promise<void>((resolve) => {
          timer = window.setTimeout(resolve, 160)
        })
      }
    }
    void start().catch((reason) => {
      if (stopped) return
      stop()
      setError(
        reason instanceof Error && !(reason instanceof DOMException)
          ? reason.message
          : 'Kamera tidak dapat digunakan. Periksa izin kamera atau masukkan kode tiket.',
      )
    })
    return stop
  }, [])

  return (
    <div className="grid gap-3">
      {error ? (
        <p role="alert" className="text-sm text-destructive">
          {error}
        </p>
      ) : (
        <p className="text-sm">Arahkan kamera ke QR pada tiket jamaah.</p>
      )}
      <video
        hidden={!!error}
        muted
        playsInline
        ref={video}
        className="max-h-80 w-full rounded-xl bg-black object-cover"
      />
      <Button variant="outline" onClick={onClose}>
        Tutup pemindai
      </Button>
    </div>
  )
}
