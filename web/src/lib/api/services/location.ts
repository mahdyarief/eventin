import { HTTP_METHOD } from '@/types/api'

import type { LocationMethods, LocationResources } from './types/location'

import { clientResource } from '../resource'

const path = '/api/v1/locations'

const methods: LocationMethods = [
  HTTP_METHOD.GET,
  HTTP_METHOD.POST,
  HTTP_METHOD.PUT,
  HTTP_METHOD.DELETE,
]

const resources = (): LocationResources => {
  return {
    ...clientResource(path, methods),
  }
}

export const locationServices = resources()
