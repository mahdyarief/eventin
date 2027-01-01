export type WaitlistStatus = 'waiting' | 'offered' | 'claimed' | 'expired' | 'cancelled'

export interface WaitlistJoinRequest {
  name: string
  email: string
  phone?: string
  session_id?: string | null
  area?: 'ikhwan' | 'akhwat' | ''
  answers?: Record<string, unknown>
}

export interface WaitlistEntry {
  id: string
  event_id: string
  session_id?: string | null
  session_title?: string
  area?: 'ikhwan' | 'akhwat' | ''
  name: string
  email: string
  phone: string
  status: WaitlistStatus
  offered_at?: string | null
  offer_expires_at?: string | null
  claimed_at?: string | null
  registration_id?: string | null
  position?: number
  created_at: string
  updated_at: string
}

export interface WaitlistOfferPreview {
  name: string
  email: string
  session_title?: string
  area?: 'ikhwan' | 'akhwat' | ''
  status: WaitlistStatus
  offer_expires_at?: string | null
}

export interface WaitlistAdvanceOffer {
  id: string
  name: string
  email: string
  offer_expires_at?: string | null
  email_sent: boolean
}

export interface WaitlistAdvanceResult {
  expired_count: number
  offered_count: number
  entries: WaitlistAdvanceOffer[]
}
