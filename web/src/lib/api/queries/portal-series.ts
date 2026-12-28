import { mutationOptions, queryOptions } from '@tanstack/react-query'
import { portalSeriesServices } from '../services/portal-series'
import { publicEvents, type FamilyRegistration, type Registration } from '../services/public-events'

export async function registerSeriesMeeting(slug: string, body: Registration) {
  return (await publicEvents.register(slug, body)).data.data
}

export async function registerSeriesFamilyMeeting(slug: string, body: FamilyRegistration) {
  return (await publicEvents.registerFamily(slug, body)).data.data
}

export const portalSeriesQueries = {
  publicDetail: (slug: string) =>
    queryOptions({
      queryKey: ['portal-series', 'public', slug] as const,
      queryFn: async () => (await portalSeriesServices.publicDetail(slug)).data.data,
      enabled: Boolean(slug),
      retry: false,
    }),

  openPublicMaterial: (slug: string) =>
    mutationOptions({
      mutationFn: (materialId: string) => portalSeriesServices.openPublicMaterial(slug, materialId),
      gcTime: 0,
    }),

  memberList: (userId: string) =>
    queryOptions({
      queryKey: ['portal-series', 'member', userId] as const,
      queryFn: async () => (await portalSeriesServices.memberList()).data.data ?? [],
      enabled: Boolean(userId),
      retry: false,
      staleTime: 0,
      gcTime: 0,
    }),

  memberDetail: (userId: string, seriesId: string, personRef: string) =>
    queryOptions({
      queryKey: ['portal-series', 'member-detail', userId, seriesId, personRef] as const,
      queryFn: async () => (await portalSeriesServices.memberDetail(seriesId, personRef)).data.data,
      enabled: Boolean(userId && seriesId && personRef),
      retry: false,
      staleTime: 0,
      gcTime: 0,
    }),

  openMemberMaterial: (seriesId: string, personRef: string) =>
    mutationOptions({
      mutationFn: (materialId: string) =>
        portalSeriesServices.openMemberMaterial(seriesId, personRef, materialId),
      gcTime: 0,
    }),

  downloadCertificate: (seriesId: string, personRef: string) =>
    mutationOptions({
      mutationFn: async (certificateId: string) =>
        (await portalSeriesServices.downloadCertificatePdf(seriesId, personRef, certificateId))
          .data,
      gcTime: 0,
    }),
}
