import { mutationOptions, queryOptions } from '@tanstack/react-query'

import { getQueryClient } from '@/lib/providers/react-query'

import type { CreateAPIKeyDto } from '../dtos/api-key'

import { apiKeyServices } from '../services/api-key'

import { accessKeys } from './access'

const API_KEYS_KEY = 'admin-api-keys'

export const apiKeyKeys = {
  all: [API_KEYS_KEY] as const,
}

const invalidateAPIKeys = () =>
  Promise.all([
    getQueryClient().invalidateQueries({ queryKey: apiKeyKeys.all }),
    getQueryClient().invalidateQueries({ queryKey: accessKeys.all }),
  ])

export const apiKeyQueries = {
  list: queryOptions({
    queryKey: apiKeyKeys.all,
    queryFn: async ({ signal }) => (await apiKeyServices.list(signal)).data.data,
  }),
  // Raw keys are shown once; gcTime: 0 prevents retaining mutation results longer than needed.
  create: mutationOptions({
    mutationFn: async (body: CreateAPIKeyDto) => (await apiKeyServices.create(body)).data.data,
    gcTime: 0,
    onSuccess: invalidateAPIKeys,
  }),
  revoke: mutationOptions({
    mutationFn: async (id: string) => (await apiKeyServices.revoke(id)).data,
    onSuccess: invalidateAPIKeys,
  }),
}
