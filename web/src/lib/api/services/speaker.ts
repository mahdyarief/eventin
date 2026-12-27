import { HTTP_METHOD } from '@/types/api'

import type { SpeakerMethods, SpeakerResources } from './types/speaker'

import { clientResource } from '../resource'

const path = '/api/v1/speakers'

const methods: SpeakerMethods = [
  HTTP_METHOD.GET,
  HTTP_METHOD.POST,
  HTTP_METHOD.PUT,
  HTTP_METHOD.DELETE,
]

const resources = (): SpeakerResources => {
  return {
    ...clientResource(path, methods),
  }
}

export const speakerServices = resources()
