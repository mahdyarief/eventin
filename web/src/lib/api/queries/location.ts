import { mutationOptions, queryOptions } from '@tanstack/react-query'

import { DEFAULT_PAGINATE } from '@/lib/constants/paginate'
import { getQueryClient } from '@/lib/providers/react-query'

import type { LocationFormDto } from '../dtos/master/location/schema'
import type { PaginateDto } from '../dtos/paginate'

import { services } from '../services'

export const LOCATION_QUERY_KEY = 'locations'

export const LIST_LOCATION_QUERY_KEY = (params?: PaginateDto) => {
  return [LOCATION_QUERY_KEY, 'list', params]
}

export const GET_LOCATION_QUERY_KEY = (id: string) => {
  return [LOCATION_QUERY_KEY, 'detail', id]
}

const list = (params?: PaginateDto & { search?: string; sorted?: string }) =>
  queryOptions({
    queryKey: LIST_LOCATION_QUERY_KEY(params),
    queryFn: async () => {
      const res = await services.locations.list(params ?? DEFAULT_PAGINATE)
      return res.data
    },
  })

const get = (id: string) =>
  queryOptions({
    queryKey: GET_LOCATION_QUERY_KEY(id),
    queryFn: async () => {
      const res = await services.locations.get(id)
      return res.data
    },
  })

const create = () => {
  const qc = getQueryClient()

  return mutationOptions({
    mutationFn: async (reqBody: LocationFormDto) => {
      const res = await services.locations.store(reqBody)
      return res.data
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: [LOCATION_QUERY_KEY] })
    },
  })
}

const update = (id: string) => {
  const qc = getQueryClient()

  return mutationOptions({
    mutationFn: async (reqBody: LocationFormDto) => {
      const res = await services.locations.update(id, reqBody)
      return res.data
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: [LOCATION_QUERY_KEY] })
    },
  })
}

const del = () => {
  const qc = getQueryClient()

  return mutationOptions({
    mutationFn: async (id: string) => {
      const res = await services.locations.delete(id)
      return res.data
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: [LOCATION_QUERY_KEY] })
    },
  })
}

export const locationQueries = { list, get, create, update, delete: del } as const
