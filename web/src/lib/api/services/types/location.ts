import type { HTTP_METHOD, Resources } from '@/types/api'

import type { Models } from '../../models'

export type LocationMethods = [
  HTTP_METHOD.GET,
  HTTP_METHOD.POST,
  HTTP_METHOD.PUT,
  HTTP_METHOD.DELETE,
]

export type LocationResources = Resources<LocationMethods, Models.Location>
