export type EventMaterialType = 'pdf' | 'recording'

export type MaterialAccessPolicy = 'public' | 'attended' | 'catch_up'

export interface EventMaterial {
  id: string
  event_id: string
  title: string
  description: string
  material_type: EventMaterialType
  access_policy?: MaterialAccessPolicy
  external_url: string
  original_name: string
  file_size: number
  has_file: boolean
  sort_order: number
  created_at: string
  updated_at: string
}

export interface EventMaterialPayload {
  title: string
  description: string
  material_type: EventMaterialType
  access_policy?: MaterialAccessPolicy
  external_url: string
  sort_order: number
  file?: File | null
}
