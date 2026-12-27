import { useEffect, useRef } from 'react'

import {
  KeyboardWedgeBuffer,
  parseScanCredential,
  shouldIgnoreWedgeTarget,
  type ScanCredential,
} from '@/lib/keyboard-wedge'

interface UseKeyboardWedgeOptions {
  enabled: boolean
  onScan: (credential: ScanCredential, raw: string) => void
  maxInterKeyMs?: number
  minLength?: number
}

/**
 * Listens globally for rapid Enter-terminated bursts from USB/Bluetooth
 * keyboard-wedge barcode/QR scanners without disrupting manual form inputs.
 */
export function useKeyboardWedge({
  enabled,
  onScan,
  maxInterKeyMs,
  minLength,
}: UseKeyboardWedgeOptions): void {
  const callbackRef = useRef(onScan)

  useEffect(() => {
    callbackRef.current = onScan
  }, [onScan])

  useEffect(() => {
    if (!enabled) return
    const buffer = new KeyboardWedgeBuffer({ maxInterKeyMs, minLength })

    function handleKeyDown(event: KeyboardEvent) {
      if (shouldIgnoreWedgeTarget(event.target)) {
        buffer.reset()
        return
      }
      const result = buffer.feed(event)
      if (result.status !== 'scan' || !result.value) return

      const credential = parseScanCredential(result.value)
      if (!credential) return
      event.preventDefault()
      callbackRef.current(credential, result.value)
    }

    window.addEventListener('keydown', handleKeyDown)
    return () => {
      window.removeEventListener('keydown', handleKeyDown)
      buffer.reset()
    }
  }, [enabled, maxInterKeyMs, minLength])
}
