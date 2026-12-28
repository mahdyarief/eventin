import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type { DeleteAccountDto } from '../dtos/member'
import type { PublicEvent, Ticket } from './public-events'

export type MemberTicket = {
  registration_id?: string
  event: PublicEvent
  name: string
  checked_at: string | null
  cancelled_at?: string | null
  revoked: boolean
}

const path = '/api/v1/me/tickets'

export const memberServices = {
  tickets: () => api.get<ApiItemResponse<MemberTicket[]>>(path),
  replace: (slug: string, registrationId?: string) =>
    api.post<ApiItemResponse<Ticket>>(
      path + '/' + encodeURIComponent(slug) + '/replace',
      registrationId ? { registration_id: registrationId } : undefined,
    ),
  deleteAccount: (body: DeleteAccountDto) => api.post('/api/v1/me/delete-account', body),
}
