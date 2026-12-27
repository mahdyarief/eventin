import { mutationOptions, queryOptions, useQuery } from '@tanstack/react-query'

import { env } from '@/config/env'
import { getQueryClient } from '@/lib/providers/react-query'
import { organizer, type Organizer } from '../services/organizer'

export type { Organizer } from '../services/organizer'

// Older installations can save their existing branding on the first visit.
const defaults: Organizer = {
  app_name: env.VITE_APP_NAME?.trim() || 'Eventin',
  name: env.VITE_ORGANIZER_NAME || '',
  description: env.VITE_ORGANIZER_DESCRIPTION || 'Daftar gratis dan simpan tiket QR di ponsel.',
  contact: env.VITE_ORGANIZER_CONTACT || '',
}

const key = ['organizer'] as const

export const organizerQueries = {
  detail: queryOptions({
    queryKey: key,
    queryFn: async ({ signal }) => (await organizer.get(signal)).data.data ?? defaults,
    retry: 1,
    refetchOnWindowFocus: 'always',
  }),
  save: mutationOptions({
    mutationFn: async (profile: Organizer) => (await organizer.save(profile)).data.data,
    onSuccess: async (profile) => {
      const client = getQueryClient()
      await client.cancelQueries({ queryKey: key })
      client.setQueryData(key, profile)
    },
  }),
}

export function useOrganizer() {
  return useQuery(organizerQueries.detail).data ?? defaults
}
