export type OfflineTicketStatus = 'active' | 'checked_in' | 'revoked' | 'cancelled'

/** One ticket as the server lets a scanner cache it: hashes and initials only. */
export interface OfflineManifestTicket {
  code_hash: string
  token_hash: string
  status: OfflineTicketStatus
  session_id: string | null
  gate: string
  initials: string
  updated_at: string
}

export interface OfflineManifest {
  event_id: string
  generated_at: string
  tickets: OfflineManifestTicket[]
}
