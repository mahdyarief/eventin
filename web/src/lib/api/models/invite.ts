export interface EventInvite {
  id: string
  event_id: string
  label: string
  code: string
  max_uses: number
  used_count: number
  remaining_uses: number
  expires_at?: string | null
  revoked_at?: string | null
  active: boolean
  created_at: string
}

export interface InviteCreateRequest {
  label: string
  code?: string
  max_uses: number
  expires_at?: string | null
}

export interface InviteCreateResult {
  invite: EventInvite
  token: string
  invite_url: string
}

export interface InvitePreview {
  valid: boolean
  label?: string
  code?: string
  remaining_uses: number
  expires_at?: string | null
}
