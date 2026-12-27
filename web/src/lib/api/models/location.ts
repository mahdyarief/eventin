import type { ISO8601DateString } from '@/types/time'

/** Master-data location, mirroring server/internal/models/location.go. */
export interface Location {
  id: string
  name: string
  address: string
  default_gate: string
  maps_url: string
  created_at: ISO8601DateString
  updated_at: ISO8601DateString
  deleted_at?: ISO8601DateString | null
}
