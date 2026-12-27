import type { ISO8601DateString } from '@/types/time'

/** Master-data speaker, mirroring server/internal/models/speaker.go. */
export interface Speaker {
  id: string
  name: string
  title: string
  bio: string
  created_at: ISO8601DateString
  updated_at: ISO8601DateString
  deleted_at?: ISO8601DateString | null
}
