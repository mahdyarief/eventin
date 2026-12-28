import { mutationOptions, queryOptions } from '@tanstack/react-query'
import { getQueryClient } from '@/lib/providers/react-query'
import { eventMaterials } from '../services/materials'

const adminKey = (eventId: string) => ['event-materials', 'admin', eventId] as const
const publicKey = (slug: string, token: string) =>
  ['event-materials', 'public', slug, token] as const
const seriesKey = 'event-series'

function invalidateAdmin(eventId: string) {
  const qc = getQueryClient()
  void qc.invalidateQueries({ queryKey: adminKey(eventId) })
  void qc.invalidateQueries({ queryKey: [seriesKey] })
}

export const materialQueries = {
  adminList: (eventId: string) =>
    queryOptions({
      queryKey: adminKey(eventId),
      enabled: Boolean(eventId),
      queryFn: async () => (await eventMaterials.listAdmin(eventId)).data.data ?? [],
    }),
  create: (eventId: string) =>
    mutationOptions({
      mutationFn: eventMaterials.create,
      onSuccess: () => invalidateAdmin(eventId),
    }),
  update: (eventId: string) =>
    mutationOptions({
      mutationFn: eventMaterials.update,
      onSuccess: () => invalidateAdmin(eventId),
    }),
  remove: (eventId: string) =>
    mutationOptions({
      mutationFn: eventMaterials.remove,
      onSuccess: () => invalidateAdmin(eventId),
    }),
  downloadAdminFile: () =>
    mutationOptions({
      mutationFn: async ({ eventId, materialId }: { eventId: string; materialId: string }) =>
        (await eventMaterials.downloadAdminFile(eventId, materialId)).data,
      gcTime: 0,
    }),
  publicList: (slug: string, token: string, enabled: boolean) =>
    queryOptions({
      queryKey: publicKey(slug, token),
      enabled: Boolean(slug && token && enabled),
      retry: false,
      queryFn: async () => (await eventMaterials.listPublic(slug, token)).data.data ?? [],
    }),
  downloadPublicFile: (slug: string, token: string) =>
    mutationOptions({
      mutationFn: async (materialId: string) =>
        (await eventMaterials.downloadPublicFile(slug, materialId, token)).data,
      gcTime: 0,
    }),
}
