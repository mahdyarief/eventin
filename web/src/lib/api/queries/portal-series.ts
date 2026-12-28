import { mutationOptions, queryOptions } from '@tanstack/react-query'
import type { SeriesProgress } from '../models/portal-series'
import { portalSeriesServices } from '../services/portal-series'
import { publicEvents, type FamilyRegistration, type Registration } from '../services/public-events'

const EMPTY_PROGRESS: SeriesProgress = {
  attended_count: 0,
  total_sessions: 0,
  completed_count: 0,
  attendance_percent: null,
  threshold_percent: 0,
  required_sessions: 0,
  remaining: 0,
  eligible: false,
  certificate_enabled: false,
}

export async function registerSeriesMeeting(
  slug: string,
  body: Registration,
  idempotencyKey?: string,
) {
  return (await publicEvents.register(slug, body, idempotencyKey)).data.data
}

export async function registerSeriesFamilyMeeting(
  slug: string,
  body: FamilyRegistration,
  idempotencyKey?: string,
) {
  return (await publicEvents.registerFamily(slug, body, idempotencyKey)).data.data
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
      queryFn: async () => {
        const raw = (await portalSeriesServices.memberDetail(seriesId, personRef)).data.data
        if (!raw) return raw
        return {
          ...raw,
          meetings: (raw.meetings ?? []).map((meeting) => ({
            ...meeting,
            materials: meeting.materials ?? [],
          })),
          progress: raw.progress ?? EMPTY_PROGRESS,
        }
      },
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
