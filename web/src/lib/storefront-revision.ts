import type { StorefrontRollbackDto } from './api/dtos/storefront.ts'
import type {
  StorefrontConfig,
  StorefrontRevision,
  StorefrontRevisionState,
  StorefrontSwatches,
  StorefrontView,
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

export type RestoreRequest = {
  revision: number
  expectedLiveRevision: number
}

export type RollbackErrorOutcome =
  | { kind: 'conflict'; message: string; shouldInvalidate: true; shouldCloseDialog: true }
  | { kind: 'error'; message: string; shouldInvalidate: false; shouldCloseDialog: false }

export type LiveViewSummary = Pick<StorefrontView, 'live_revision' | 'config'>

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

/** True when a storefront config has no custom theme tokens and no SEO overrides. */
export function isDefaultStorefrontConfig(config: StorefrontConfig): boolean {
  const themeKeys = Object.keys(config.theme ?? {})
  const hasTitle = Boolean(config.seo?.title?.trim())
  const hasDescription = Boolean(config.seo?.description?.trim())
  return themeKeys.length === 0 && !hasTitle && !hasDescription
}

/** Formats the live revision status banner; returns null while the live view is unknown. */
export function liveRevisionStatus(liveView: LiveViewSummary | null): string | null {
  if (!liveView) return null
  if (liveView.live_revision === 0) return 'Tampilan bawaan sedang tayang.'
  if (isDefaultStorefrontConfig(liveView.config)) {
    return `Revisi #${liveView.live_revision} sedang tayang (tampilan bawaan).`
  }
  return `Revisi #${liveView.live_revision} sedang tayang.`
}

/** Whether restoring the built-in default should be enabled for the viewer. */
export function canRestoreDefault(liveView: LiveViewSummary | null, canPublish: boolean): boolean {
  if (!canPublish || !liveView || liveView.live_revision === 0) return false
  return !isDefaultStorefrontConfig(liveView.config)
}

/** Snapshots the live revision at the moment the confirmation dialog opens. */
export function createRestoreRequest(
  targetRevision: number,
  liveRevision: number | null,
): RestoreRequest | null {
  if (liveRevision === null) return null
  return { revision: targetRevision, expectedLiveRevision: liveRevision }
}

/** Builds the rollback request payload strictly from the dialog snapshot. */
export function buildRollbackPayload(request: RestoreRequest): StorefrontRollbackDto {
  return {
    revision: request.revision,
    expected_live_revision: request.expectedLiveRevision,
  }
}

/** Decides how the UI reacts to a failed rollback: 409 closes and reloads; others stay open. */
export function resolveRollbackError(error: unknown, message: string): RollbackErrorOutcome {
  if (isConflictError(error)) {
    return { kind: 'conflict', message, shouldInvalidate: true, shouldCloseDialog: true }
  }
  return { kind: 'error', message, shouldInvalidate: false, shouldCloseDialog: false }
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
