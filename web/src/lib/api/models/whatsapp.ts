export interface WhatsAppPlaceholder {
  key: string
  label: string
  description: string
  example: string
}

export interface WhatsAppTemplateView {
  event_id?: string
  body: string
  default_body: string
  is_custom: boolean
  placeholders: WhatsAppPlaceholder[]
  updated_at?: string | null
}

export interface WhatsAppTemplateRequest {
  body: string
  reset?: boolean
}
