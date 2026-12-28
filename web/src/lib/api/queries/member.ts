import { mutationOptions, queryOptions } from '@tanstack/react-query'
import { memberServices } from '../services/member'

export type { MemberTicket } from '../services/member'

export const memberQueries = {
  tickets: (userId: string) =>
    queryOptions({
      queryKey: ['member-tickets', userId],
      queryFn: async () => (await memberServices.tickets()).data.data ?? [],
      enabled: Boolean(userId),
      retry: false,
      staleTime: 0,
      gcTime: 0,
    }),
  replace: (slug: string, registrationId?: string) =>
    mutationOptions({
      mutationFn: async () => (await memberServices.replace(slug, registrationId)).data.data,
      gcTime: 0,
    }),
  deleteAccount: () =>
    mutationOptions({
      mutationFn: (confirmEmail: string) =>
        memberServices.deleteAccount({ confirm_email: confirmEmail }),
    }),
}
