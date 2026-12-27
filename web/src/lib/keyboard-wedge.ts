export type ScanCredential = { code: string } | { token: string }

export interface WedgeKeyEvent {
  key: string
  timeStamp: number
  ctrlKey?: boolean
  metaKey?: boolean
  altKey?: boolean
}

export interface WedgeFeedResult {
  status: 'ignored' | 'buffering' | 'scan'
  value?: string
}

export interface KeyboardWedgeOptions {
  /** Maximum milliseconds between consecutive keystrokes emitted by a scanner. */
  maxInterKeyMs?: number
  /** Minimum payload length required to treat an Enter-terminated burst as a scan. */
  minLength?: number
  /** Maximum payload length allowed (matches backend token limit). */
  maxLength?: number
}

const DEFAULT_MAX_INTER_KEY_MS = 60
const DEFAULT_MIN_LENGTH = 4
const DEFAULT_MAX_LENGTH = 256
const MAX_CODE_LENGTH = 16
const COMPACT_CODE_PATTERN = /^[A-Za-z0-9]+$/

/**
 * Classifies raw scanner text into either a short ticket code or a full QR token.
 * Returns null for empty or overly long payloads.
 */
export function parseScanCredential(raw: string): ScanCredential | null {
  const trimmed = raw.trim()
  if (!trimmed || trimmed.length > DEFAULT_MAX_LENGTH) return null

  const compact = trimmed.replace(/[-\s]+/g, '')
  if (
    compact.length > 0 &&
    compact.length <= MAX_CODE_LENGTH &&
    COMPACT_CODE_PATTERN.test(compact)
  ) {
    return { code: compact.toUpperCase() }
  }

  return { token: trimmed }
}

/**
 * Returns true when a keydown target belongs to a manual form control and should
 * not be intercepted by the global keyboard-wedge listener.
 * Dedicated scanner inputs opt in via `data-scanner-input="true"`.
 */
export function shouldIgnoreWedgeTarget(target: EventTarget | null): boolean {
  if (!target || typeof target !== 'object') return false
  const el = target as {
    tagName?: string
    isContentEditable?: boolean
    getAttribute?: (name: string) => string | null
  }
  if (el.getAttribute?.('data-scanner-input') === 'true') return false
  if (el.isContentEditable) return true
  const tag = el.tagName?.toUpperCase()
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT'
}

/**
 * Accumulates rapid keystrokes from USB/Bluetooth HID keyboard-wedge scanners
 * and emits a scan only when terminated by Enter within timing thresholds.
 */
export class KeyboardWedgeBuffer {
  private readonly maxInterKeyMs: number
  private readonly minLength: number
  private readonly maxLength: number
  private buffer = ''
  private lastKeyAt = 0

  constructor(options: KeyboardWedgeOptions = {}) {
    this.maxInterKeyMs = options.maxInterKeyMs ?? DEFAULT_MAX_INTER_KEY_MS
    this.minLength = options.minLength ?? DEFAULT_MIN_LENGTH
    this.maxLength = options.maxLength ?? DEFAULT_MAX_LENGTH
  }

  reset(): void {
    this.buffer = ''
    this.lastKeyAt = 0
  }

  feed(event: WedgeKeyEvent): WedgeFeedResult {
    if (event.ctrlKey || event.metaKey || event.altKey) {
      return { status: 'ignored' }
    }

    if (event.key === 'Enter') {
      return this.flush(event.timeStamp)
    }

    if (event.key.length !== 1) {
      this.handleNonPrintable(event.key)
      return { status: 'ignored' }
    }

    const elapsed = this.lastKeyAt > 0 ? event.timeStamp - this.lastKeyAt : Infinity
    if (this.buffer.length === 0 || elapsed > this.maxInterKeyMs) {
      this.buffer = event.key
      this.lastKeyAt = event.timeStamp
      return { status: 'buffering' }
    }

    if (this.buffer.length >= this.maxLength) {
      this.reset()
      return { status: 'ignored' }
    }

    this.buffer += event.key
    this.lastKeyAt = event.timeStamp
    return { status: 'buffering' }
  }

  private handleNonPrintable(key: string): void {
    if (key === 'Escape' || key === 'Tab') this.reset()
  }

  private flush(timeStamp: number): WedgeFeedResult {
    const elapsed = this.lastKeyAt > 0 ? timeStamp - this.lastKeyAt : Infinity
    const candidate = this.buffer
    this.reset()

    if (candidate.length < this.minLength || elapsed > this.maxInterKeyMs * 2) {
      return { status: 'ignored' }
    }
    return { status: 'scan', value: candidate }
  }
}

export type CheckInToneKind = 'accepted' | 'warning' | 'error'

/**
 * Plays a short optional feedback beep via Web Audio API.
 * Silently no-ops when AudioContext is unavailable or blocked by autoplay policy.
 */
export function playCheckInTone(kind: CheckInToneKind): void {
  if (typeof window === 'undefined') return
  const AudioCtx =
    window.AudioContext ??
    (window as Window & { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!AudioCtx) return

  try {
    const ctx = new AudioCtx()
    const osc = ctx.createOscillator()
    const gain = ctx.createGain()
    osc.connect(gain)
    gain.connect(ctx.destination)

    const now = ctx.currentTime
    const profile: Record<CheckInToneKind, { freq: number; endFreq: number; duration: number }> = {
      accepted: { freq: 880, endFreq: 1174, duration: 0.14 },
      warning: { freq: 520, endFreq: 440, duration: 0.22 },
      error: { freq: 240, endFreq: 180, duration: 0.28 },
    }
    const { freq, endFreq, duration } = profile[kind]
    osc.type = kind === 'accepted' ? 'sine' : 'triangle'
    osc.frequency.setValueAtTime(freq, now)
    osc.frequency.linearRampToValueAtTime(endFreq, now + duration)
    gain.gain.setValueAtTime(0.12, now)
    gain.gain.exponentialRampToValueAtTime(0.001, now + duration)
    osc.start(now)
    osc.stop(now + duration)
    window.setTimeout(
      () => {
        void ctx.close()
      },
      duration * 1000 + 80,
    )
  } catch {
    // Ignore audio errors on restricted devices.
  }
}
