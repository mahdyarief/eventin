import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'

export interface OrganizerText {
  app_name: string
  name: string
  description: string
  contact: string
}

export interface Organizer extends OrganizerText {
  /** Site-relative image URLs; "" while the default is in use. */
  logo_url: string
  icon_url: string
  hero_url: string
  /** No picture at all, the default included. */
  hero_hidden: boolean
}

export type SiteImageKind = 'logo' | 'icon' | 'hero'

const path = '/api/v1/organizer'

export const organizer = {
  get: (signal: AbortSignal) => api.get<ApiItemResponse<Organizer | null>>(path, { signal }),
  save: (profile: OrganizerText) => api.put<ApiItemResponse<Organizer>>(path, profile),
  uploadImage: ({ kind, file }: { kind: SiteImageKind; file: File }) => {
    const form = new FormData()
    form.append('file', file)
    return api.post<ApiItemResponse<Organizer>>(`${path}/${kind}`, form)
  },
  deleteImage: (kind: SiteImageKind) => api.delete<ApiItemResponse<Organizer>>(`${path}/${kind}`),
  setHeroHidden: (hidden: boolean) =>
    api.put<ApiItemResponse<Organizer>>(`${path}/hero`, { hidden }),
}
