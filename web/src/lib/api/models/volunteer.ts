export type VolunteerStatus = 'active' | 'standby' | 'inactive'

export interface EventVolunteer {
  id: string
  event_id: string
  name: string
  phone: string
  email: string
  role: string
  status: VolunteerStatus
  notes: string
  shift_count: number
  created_at: string
  updated_at: string
}

export interface VolunteerInput {
  name: string
  phone: string
  email: string
  role: string
  status: VolunteerStatus
  notes: string
}

export interface EventVolunteerShift {
  id: string
  event_id: string
  volunteer_id: string
  volunteer_name: string
  volunteer_role: string
  session_id?: string | null
  session_title: string
  task: string
  location: string
  starts_at: string
  ends_at: string
  notes: string
  created_at: string
  updated_at: string
}

export interface VolunteerShiftInput {
  volunteer_id: string
  session_id?: string | null
  task: string
  location: string
  starts_at: string
  ends_at: string
  notes: string
}
