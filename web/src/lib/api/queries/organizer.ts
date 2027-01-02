import { mutationOptions, queryOptions, useQuery } from '@tanstack/react-query'

import { env } from '@/config/env'
import { getQueryClient } from '@/lib/providers/react-query'
import { readHeadIdentity } from '@/lib/site-head'
import { organizer, type Organizer, type OrganizerText } from '../services/organizer'

export type { Organizer, SiteImageKind } from '../services/organizer'

const head = readHeadIdentity(document)

// Older installations can save their existing branding on the first visit.
const defaults: Organizer = {
  app_name: env.VITE_APP_NAME?.trim() || 'Eventin',
  name: env.VITE_ORGANIZER_NAME || '',
  description: env.VITE_ORGANIZER_DESCRIPTION || 'Daftar gratis dan simpan tiket QR di ponsel.',
  contact: env.VITE_ORGANIZER_CONTACT || '',
  logo_url: '',
  icon_url: '',
  hero_url: '',
  hero_hidden: false,
}

const beforeLoad: Organizer = {
  ...defaults,
  ...head,
  app_name: head.app_name || defaults.app_name,
}

const key = ['organizer'] as const

async function storeProfile(profile: Organizer) {
  const client = getQueryClient()
  await client.cancelQueries({ queryKey: key })
  client.setQueryData(key, profile)
}

export const organizerQueries = {
  detail: queryOptions({
    queryKey: key,
    queryFn: async ({ signal }) => (await organizer.get(signal)).data.data ?? defaults,
    retry: 1,
    refetchOnWindowFocus: 'always',
  }),
  save: mutationOptions({
    mutationFn: async (profile: OrganizerText) => (await organizer.save(profile)).data.data,
    onSuccess: storeProfile,
  }),
  uploadImage: mutationOptions({
    mutationFn: async (input: Parameters<typeof organizer.uploadImage>[0]) =>
      (await organizer.uploadImage(input)).data.data,
    onSuccess: storeProfile,
  }),
  deleteImage: mutationOptions({
    mutationFn: async (kind: Parameters<typeof organizer.deleteImage>[0]) =>
      (await organizer.deleteImage(kind)).data.data,
    onSuccess: storeProfile,
  }),
  setHeroHidden: mutationOptions({
    mutationFn: async (hidden: boolean) => (await organizer.setHeroHidden(hidden)).data.data,
    onSuccess: storeProfile,
  }),
}

export function useOrganizer() {
  return useQuery(organizerQueries.detail).data ?? beforeLoad
}
