import { mutationOptions, queryOptions } from '@tanstack/react-query'

import { getQueryClient } from '@/lib/providers/react-query'

import type {
  EventSeriesFormDto,
  SeriesEventCompletionDto,
  SeriesMatrixParams,
  SeriesRecurrenceCommitDto,
  SeriesRecurrenceRequestDto,
} from '../dtos/series'
import { services } from '../services'

export const SERIES_QUERY_KEY = 'event-series'

export const seriesQueries = {
  list: (params?: { search?: string; limit?: number; offset?: number }) =>
    queryOptions({
      queryKey: [SERIES_QUERY_KEY, 'list', params],
      queryFn: async () => {
        const res = await services.series.list(params)
        return res.data
      },
    }),
  eventLinks: () =>
    queryOptions({
      queryKey: [SERIES_QUERY_KEY, 'event-links'],
      queryFn: async () => {
        const res = await services.series.eventLinks()
        return res.data.data ?? []
      },
    }),
  detail: (id: string) =>
    queryOptions({
      queryKey: [SERIES_QUERY_KEY, 'detail', id],
      enabled: Boolean(id),
      queryFn: async () => {
        const res = await services.series.get(id)
        return res.data.data
      },
    }),
  matrix: (id: string, params?: SeriesMatrixParams) =>
    queryOptions({
      queryKey: [SERIES_QUERY_KEY, 'matrix', id, params],
      enabled: Boolean(id),
      queryFn: async () => {
        const res = await services.series.matrix(id, params)
        return res.data.data
      },
    }),
  materials: (id: string) =>
    queryOptions({
      queryKey: [SERIES_QUERY_KEY, 'materials', id],
      enabled: Boolean(id),
      queryFn: async () => {
        const res = await services.series.materials(id)
        return res.data.data
      },
    }),
  attendance: (id: string) =>
    queryOptions({
      queryKey: [SERIES_QUERY_KEY, 'attendance', id],
      enabled: Boolean(id),
      queryFn: async () => {
        const res = await services.series.attendance(id)
        return res.data.data
      },
    }),
  create: () => {
    const qc = getQueryClient()
    return mutationOptions({
      mutationFn: async (body: EventSeriesFormDto) => {
        const res = await services.series.create(body)
        return res.data.data
      },
      onSuccess: () => {
        qc.invalidateQueries({ queryKey: [SERIES_QUERY_KEY] })
      },
    })
  },
  update: () => {
    const qc = getQueryClient()
    return mutationOptions({
      mutationFn: async ({ id, body }: { id: string; body: EventSeriesFormDto }) => {
        const res = await services.series.update(id, body)
        return res.data.data
      },
      onSuccess: () => {
        qc.invalidateQueries({ queryKey: [SERIES_QUERY_KEY] })
      },
    })
  },
  delete: () => {
    const qc = getQueryClient()
    return mutationOptions({
      mutationFn: async (id: string) => {
        await services.series.delete(id)
      },
      onSuccess: () => {
        qc.invalidateQueries({ queryKey: [SERIES_QUERY_KEY] })
      },
    })
  },
  setEvents: () => {
    const qc = getQueryClient()
    return mutationOptions({
      mutationFn: async ({
        id,
        eventIds,
        expectedUpdatedAt,
      }: {
        id: string
        eventIds: string[]
        expectedUpdatedAt?: string
      }) => {
        const res = await services.series.setEvents(id, eventIds, expectedUpdatedAt)
        return res.data.data
      },
      onSuccess: () => {
        qc.invalidateQueries({ queryKey: [SERIES_QUERY_KEY] })
      },
    })
  },
  setEventCompletion: () => {
    const qc = getQueryClient()
    return mutationOptions({
      mutationFn: async ({
        id,
        eventId,
        body,
      }: {
        id: string
        eventId: string
        body: SeriesEventCompletionDto
      }) => {
        const res = await services.series.setEventCompletion(id, eventId, body)
        return res.data.data
      },
      onSuccess: () => {
        qc.invalidateQueries({ queryKey: [SERIES_QUERY_KEY] })
      },
    })
  },
  previewRecurrences: () =>
    mutationOptions({
      mutationFn: async ({ id, body }: { id: string; body: SeriesRecurrenceRequestDto }) => {
        const res = await services.series.previewRecurrences(id, body)
        return res.data.data
      },
    }),
  commitRecurrences: () => {
    const qc = getQueryClient()
    return mutationOptions({
      mutationFn: async ({
        id,
        body,
        idempotencyKey,
      }: {
        id: string
        body: SeriesRecurrenceCommitDto
        idempotencyKey: string
      }) => {
        const res = await services.series.commitRecurrences(id, body, idempotencyKey)
        return res.data.data
      },
      onSuccess: () => {
        qc.invalidateQueries({ queryKey: [SERIES_QUERY_KEY] })
        qc.invalidateQueries({ queryKey: ['admin-events'] })
      },
    })
  },
  certificatePdf: async (seriesId: string, certificateId: string) =>
    (await services.series.certificatePdf(seriesId, certificateId)).data,
  certificatePdfUrl: (seriesId: string, certificateId: string) =>
    services.series.certificatePdfUrl(seriesId, certificateId),
  issueCertificates: () => {
    const qc = getQueryClient()
    return mutationOptions({
      mutationFn: async (id: string) => {
        const res = await services.series.issueCertificates(id)
        return res.data.data
      },
      onSuccess: () => {
        qc.invalidateQueries({ queryKey: [SERIES_QUERY_KEY] })
      },
    })
  },
} as const
