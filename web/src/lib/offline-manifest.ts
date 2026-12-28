// Local validation of a scan against the offline manifest. The result is
// provisional: the server re-checks every queued scan when it syncs.
import type { OfflineManifest, OfflineManifestTicket } from '@/lib/api/models/offline-manifest'

import { type AsyncKeyValueStore, MANIFEST_STORE, openIndexedDbStore } from './offline-store.ts'

export type OfflineValidationResult = 'valid' | 'already_checked_in' | 'revoked' | 'not_found'

export interface OfflineValidation {
  result: OfflineValidationResult
  ticket?: OfflineManifestTicket
}

export type ManifestStore = AsyncKeyValueStore<OfflineManifest>

export function manifestKey(eventId: string, userId: string): string {
  return `${encodeURIComponent(userId)}:${eventId}`
}

/** Same normalization the server applies to manual codes before hashing. */
export function normalizeTicketCode(code: string): string {
  return code.trim().replace(/[-\s]/g, '').toUpperCase()
}

export async function sha256Hex(value: string): Promise<string> {
  const digest = await globalThis.crypto.subtle.digest('SHA-256', new TextEncoder().encode(value))
  return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, '0')).join('')
}

const RESULT_BY_STATUS: Record<OfflineManifestTicket['status'], OfflineValidationResult> = {
  active: 'valid',
  checked_in: 'already_checked_in',
  revoked: 'revoked',
  cancelled: 'revoked',
}

/**
 * Looks a scanned value up in the manifest: as a manual code (normalized like
 * the server does) and as a QR token (taken as is).
 */
export async function validateOfflineCode(
  manifest: OfflineManifest,
  code: string,
): Promise<OfflineValidation> {
  const raw = code.trim()
  if (!raw) return { result: 'not_found' }
  const [codeHash, tokenHash] = await Promise.all([
    sha256Hex(normalizeTicketCode(raw)),
    sha256Hex(raw),
  ])
  const ticket = manifest.tickets.find(
    (entry) => entry.code_hash === codeHash || entry.token_hash === tokenHash,
  )
  if (!ticket) return { result: 'not_found' }
  return { result: RESULT_BY_STATUS[ticket.status], ticket }
}

/** Marks a ticket attended locally so a second offline scan is refused. */
export function markTicketCheckedIn(
  manifest: OfflineManifest,
  ticket: OfflineManifestTicket,
  now: string = new Date().toISOString(),
): OfflineManifest {
  return {
    ...manifest,
    tickets: manifest.tickets.map((entry) =>
      entry === ticket ? { ...entry, status: 'checked_in', updated_at: now } : entry,
    ),
  }
}

// Without IndexedDB the manifest lives only as long as the tab: it can hold
// thousands of tickets, more than localStorage reliably accepts.
const memoryManifests = new Map<string, OfflineManifest>()
const memoryStore: ManifestStore = {
  entries: async () => [...memoryManifests],
  get: async (key) => memoryManifests.get(key),
  set: async (key, value) => {
    memoryManifests.set(key, value)
  },
  delete: async (key) => {
    memoryManifests.delete(key)
  },
}

async function defaultManifestStore(): Promise<ManifestStore> {
  try {
    return (await openIndexedDbStore<OfflineManifest>(MANIFEST_STORE)) ?? memoryStore
  } catch {
    return memoryStore
  }
}

export async function loadOfflineManifest(
  eventId: string,
  userId: string,
  store?: ManifestStore,
): Promise<OfflineManifest | null> {
  try {
    const target = store ?? (await defaultManifestStore())
    const manifest = await target.get(manifestKey(eventId, userId))
    return manifest?.event_id === eventId && Array.isArray(manifest.tickets) ? manifest : null
  } catch {
    return null
  }
}

export async function saveOfflineManifest(
  eventId: string,
  userId: string,
  manifest: OfflineManifest,
  store?: ManifestStore,
): Promise<void> {
  const target = store ?? (await defaultManifestStore())
  await target.set(manifestKey(eventId, userId), manifest)
}
