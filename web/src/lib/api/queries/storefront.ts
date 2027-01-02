import { infiniteQueryOptions, mutationOptions, queryOptions } from '@tanstack/react-query'

import { getQueryClient } from '@/lib/providers/react-query'

import type { StorefrontRollbackDto } from '../dtos/storefront'
import type { StorefrontRevisionsPage } from '../models/storefront'

import { storefrontServices } from '../services/storefront'

import { accessKeys } from './access'

const STOREFRONT_KEY = 'admin-storefront'
export const STOREFRONT_HISTORY_LIMIT = 20

export const storefrontKeys = {
  all: [STOREFRONT_KEY] as const,
  live: [STOREFRONT_KEY, 'live'] as const,
  revisions: (limit: number = STOREFRONT_HISTORY_LIMIT) =>
    [STOREFRONT_KEY, 'revisions', limit] as const,
}

const invalidateStorefront = () =>
  Promise.all([
    getQueryClient().invalidateQueries({ queryKey: storefrontKeys.all }),
    getQueryClient().invalidateQueries({ queryKey: accessKeys.all }),
  ])

export const storefrontQueries = {
  live: queryOptions({
    queryKey: storefrontKeys.live,
    queryFn: async ({ signal }) => (await storefrontServices.get('live', signal)).data.data,
  }),
  revisions: (limit: number = STOREFRONT_HISTORY_LIMIT) =>
    infiniteQueryOptions({
      queryKey: storefrontKeys.revisions(limit),
      queryFn: async ({ pageParam, signal }): Promise<StorefrontRevisionsPage> => {
        const { data } = await storefrontServices.revisions(
          { limit, before: pageParam ?? undefined },
          signal,
        )
        return { items: data.data, next_before: data.metadata.next_before }
      },
      initialPageParam: null as number | null,
      getNextPageParam: (page) => page.next_before ?? undefined,
    }),
  rollback: mutationOptions({
    mutationFn: async (body: StorefrontRollbackDto) =>
      (await storefrontServices.rollback(body)).data.data,
    // Never retry rollback automatically: a 409 must reload history first.
    retry: false,
    onSuccess: invalidateStorefront,
  }),
  preview: mutationOptions({
    mutationFn: async (revision: number) => (await storefrontServices.preview(revision)).data.data,
    retry: false,
  }),
}
