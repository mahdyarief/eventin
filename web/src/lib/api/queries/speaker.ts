import { mutationOptions, queryOptions } from '@tanstack/react-query'

import { DEFAULT_PAGINATE } from '@/lib/constants/paginate'
import { getQueryClient } from '@/lib/providers/react-query'

import type { SpeakerFormDto } from '../dtos/master/speaker/schema'
import type { PaginateDto } from '../dtos/paginate'

import { services } from '../services'

export const SPEAKER_QUERY_KEY = 'speakers'

export const LIST_SPEAKER_QUERY_KEY = (params?: PaginateDto) => {
  return [SPEAKER_QUERY_KEY, 'list', params]
}

export const GET_SPEAKER_QUERY_KEY = (id: string) => {
  return [SPEAKER_QUERY_KEY, 'detail', id]
}

const list = (params?: PaginateDto & { search?: string; sorted?: string }) =>
  queryOptions({
    queryKey: LIST_SPEAKER_QUERY_KEY(params),
    queryFn: async () => {
      const res = await services.speakers.list(params ?? DEFAULT_PAGINATE)
      return res.data
    },
  })

const get = (id: string) =>
  queryOptions({
    queryKey: GET_SPEAKER_QUERY_KEY(id),
    queryFn: async () => {
      const res = await services.speakers.get(id)
      return res.data
    },
  })

const create = () => {
  const qc = getQueryClient()

  return mutationOptions({
    mutationFn: async (reqBody: SpeakerFormDto) => {
      const res = await services.speakers.store(reqBody)
      return res.data
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: [SPEAKER_QUERY_KEY] })
    },
  })
}

const update = (id: string) => {
  const qc = getQueryClient()

  return mutationOptions({
    mutationFn: async (reqBody: SpeakerFormDto) => {
      const res = await services.speakers.update(id, reqBody)
      return res.data
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: [SPEAKER_QUERY_KEY] })
    },
  })
}

const del = () => {
  const qc = getQueryClient()

  return mutationOptions({
    mutationFn: async (id: string) => {
      const res = await services.speakers.delete(id)
      return res.data
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: [SPEAKER_QUERY_KEY] })
    },
  })
}

export const speakerQueries = { list, get, create, update, delete: del } as const
