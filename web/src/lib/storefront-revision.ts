import type {
  StorefrontRevision,
  StorefrontRevisionState,
  StorefrontSwatches,
} from './api/models/storefront.ts'

export type RevisionBadgeInfo = {
  label: string
  variant: 'success' | 'secondary'
}

export type RevisionActions = {
  canPreview: boolean
  canRestore: boolean
}

export type RestoreDialogCopy = {
  title: string
  description: string
  confirmLabel: string
}

const STATE_BADGES: Partial<Record<StorefrontRevisionState, RevisionBadgeInfo>> = {
  live: { label: 'Tayang', variant: 'success' },
  draft: { label: 'Draf', variant: 'secondary' },
}

/** Formats the revision actor for all four combinations of user and API key. */
export function revisionActorLabel(
  revision: Pick<StorefrontRevision, 'created_by_name' | 'api_key_name'>,
): string {
  const actor = revision.created_by_name?.trim() || 'Pengguna dihapus'
  const key = revision.api_key_name?.trim()
  if (!key) return actor
  return `${actor} lewat kunci ${key}`
}

/** Returns badge copy for live/draft revisions, or null for historical rows. */
export function revisionStateBadge(state: StorefrontRevisionState): RevisionBadgeInfo | null {
  return STATE_BADGES[state] ?? null
}

/** Computes available row actions from user publish permission and row state. */
export function revisionRowActions(
  revision: Pick<StorefrontRevision, 'state'>,
  canPublish: boolean,
): RevisionActions {
  return {
    canPreview: true,
    canRestore: canPublish && revision.state !== 'live',
  }
}

/** Reads the currently live revision number from loaded rows (0 when default). */
export function currentLiveRevision(
  revisions: readonly Pick<StorefrontRevision, 'number' | 'state'>[],
): number {
  return revisions.find((revision) => revision.state === 'live')?.number ?? 0
}

/** Whether restoring the built-in default should be enabled for the viewer. */
export function canRestoreDefault(
  revisions: readonly Pick<StorefrontRevision, 'number' | 'state'>[],
  canPublish: boolean,
): boolean {
  return canPublish && currentLiveRevision(revisions) > 0
}

/** Copy for the restore confirmation dialog (revision 0 means built-in default). */
export function restoreDialogCopy(revision: number): RestoreDialogCopy {
  if (revision === 0) {
    return {
      title: 'Kembali ke tampilan bawaan?',
      description:
        'Tampilan bawaan akan langsung terlihat pengunjung. Draf yang belum terbit akan dibuang.',
      confirmLabel: 'Pulihkan',
    }
  }
  return {
    title: `Pulihkan revisi ${revision}?`,
    description: `Tampilan revisi ${revision} akan langsung terlihat pengunjung. Draf yang belum terbit akan dibuang.`,
    confirmLabel: 'Pulihkan',
  }
}

/** Accessible Indonesian description for the three storefront color swatches. */
export function swatchesLabel(swatches: StorefrontSwatches): string {
  return `Contoh warna: latar ${swatches.background}, utama ${swatches.primary}, aksen ${swatches.accent}`
}

/** Returns the HTTP status carried by an axios-like error, if any. */
export function errorHttpStatus(error: unknown): number | undefined {
  return (error as { response?: { status?: number } } | undefined)?.response?.status
}

/** True when a server failure is an optimistic-concurrency conflict (HTTP 409). */
export function isConflictError(error: unknown): boolean {
  return errorHttpStatus(error) === 409
}

/** Accepts same-origin relative paths or http(s) URLs before opening a preview tab. */
export function isSafePreviewUrl(raw: string): boolean {
  const trimmed = raw.trim()
  if (!trimmed) return false
  if (trimmed.startsWith('/') && !trimmed.startsWith('//')) return true
  try {
    const parsed = new URL(trimmed)
    return parsed.protocol === 'http:' || parsed.protocol === 'https:'
  } catch {
    return false
  }
}
