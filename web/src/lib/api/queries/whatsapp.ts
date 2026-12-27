import { mutationOptions, queryOptions } from '@tanstack/react-query'

import { getQueryClient } from '@/lib/providers/react-query'
import type { WhatsAppTemplateRequest } from '../models/whatsapp'
import { whatsappTemplateService } from '../services/whatsapp'

const defaultKey = ['whatsapp-template', 'default'] as const
const eventKey = (eventId: string) => ['whatsapp-template', 'event', eventId] as const

export const whatsappTemplateQueries = {
  default: () =>
    queryOptions({
      queryKey: defaultKey,
      queryFn: async ({ signal }) => (await whatsappTemplateService.getDefault(signal)).data.data,
      staleTime: 60_000,
    }),
  saveDefault: () =>
    mutationOptions({
      mutationFn: async (body: WhatsAppTemplateRequest) =>
        (await whatsappTemplateService.saveDefault(body)).data.data,
      onSuccess: (data) => {
        const client = getQueryClient()
        client.setQueryData(defaultKey, data)
      },
    }),
  event: (eventId: string) =>
    queryOptions({
      queryKey: eventKey(eventId),
      queryFn: async ({ signal }) =>
        (await whatsappTemplateService.getEvent(eventId, signal)).data.data,
    }),
  saveEvent: (eventId: string) =>
    mutationOptions({
      mutationFn: async (body: WhatsAppTemplateRequest) =>
        (await whatsappTemplateService.saveEvent(eventId, body)).data.data,
      onSuccess: (data) => {
        const client = getQueryClient()
        client.setQueryData(eventKey(eventId), data)
        void client.invalidateQueries({ queryKey: ['events'] })
      },
    }),
}
