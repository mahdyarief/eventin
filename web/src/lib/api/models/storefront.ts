import type { ISO8601DateString } from '@/types/time'

export type StorefrontRevisionState = 'live' | 'draft' | 'history'

export interface StorefrontSwatches {
  background: string
  primary: string
  accent: string
}

/** One row of GET /api/v1/storefront/revisions. */
export interface StorefrontRevision {
  number: number
  schema_version: number
  note: string
  state: StorefrontRevisionState
  restored_from: number | null
  created_by_name: string | null
  api_key_name: string | null
  created_at: ISO8601DateString
  published_at: ISO8601DateString | null
  swatches: StorefrontSwatches
}

/** `metadata` of GET /api/v1/storefront/revisions. */
export interface StorefrontRevisionsMeta {
  next_before: number | null
}

/** One keyset page of revision history, as the history panel consumes it. */
export interface StorefrontRevisionsPage {
  items: StorefrontRevision[]
  next_before: number | null
}

export interface StorefrontSEO {
  title?: string
  description?: string
}

export interface StorefrontConfig {
  schema_version: number
  theme: Record<string, string>
  seo: StorefrontSEO
}

export interface StorefrontContrast {
  foreground: string
  background: string
  ratio: number
  required: number
}

/** Response data of GET /api/v1/storefront and POST /api/v1/storefront/rollback. */
export interface StorefrontView {
  revision: number
  config: StorefrontConfig
  resolved_theme: Record<string, string>
  contrast: StorefrontContrast[]
  live_revision: number
  draft_revision: number | null
  head_revision: number
}

/** Response data of POST /api/v1/storefront/revisions/:number/preview. */
export interface StorefrontPreviewLink {
  url: string
  expires_at: ISO8601DateString
}
