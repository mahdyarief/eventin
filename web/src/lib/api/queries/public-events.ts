import { mutationOptions, queryOptions } from '@tanstack/react-query'
import { getQueryClient } from '@/lib/providers/react-query'
import type { WaitlistJoinRequest } from '../models/waitlist'
import {
  publicEvents,
  type FamilyRegistration,
  type Registration,
  type RSVPStatus,
} from '../services/public-events'

export type {
  FamilyTicketBatch,
  PublicEvent,
  RSVPStatus,
  Ticket,
  TicketRSVPState,
} from '../services/public-events'

const publicKey = ['public-events'] as const
// The registration window may change even when the server returns identical dates.
const refreshSchedule = { refetchInterval: 60_000, structuralSharing: false }

export const publicEventQueries = {
  list: queryOptions({
    queryKey: publicKey,
    queryFn: async () => (await publicEvents.list()).data.data ?? [],
    retry: 1,
    ...refreshSchedule,
  }),
  detail: (slug: string) =>
    queryOptions({
      queryKey: [...publicKey, slug],
      queryFn: async () => (await publicEvents.detail(slug)).data.data,
      retry: false,
      ...refreshSchedule,
    }),
  recordView: (slug: string) =>
    mutationOptions({
      mutationFn: async () => (await publicEvents.recordView(slug)).data.data,
      retry: false,
      gcTime: 0,
    }),
  register: (slug: string) =>
    mutationOptions({
      mutationFn: async (body: Registration) => (await publicEvents.register(slug, body)).data.data,
      onSettled: () => {
        void getQueryClient().invalidateQueries({ queryKey: publicKey })
      },
      gcTime: 0,
    }),
  registerFamily: (slug: string) =>
    mutationOptions({
      mutationFn: async (body: FamilyRegistration) =>
        (await publicEvents.registerFamily(slug, body)).data.data,
      onSettled: () => {
        void getQueryClient().invalidateQueries({ queryKey: publicKey })
      },
      gcTime: 0,
    }),
  request: (slug: string) =>
    mutationOptions({
      mutationFn: async (email: string) => {
        await publicEvents.request(slug, email)
      },
      gcTime: 0,
    }),
  replace: (slug: string) =>
    mutationOptions({
      mutationFn: async (token: string) => (await publicEvents.replace(slug, token)).data.data,
      gcTime: 0,
    }),
  preview: (slug: string, token: string) =>
    queryOptions({
      queryKey: ['ticket-preview', slug, token],
      queryFn: async () => (await publicEvents.preview(slug, token)).data.data,
      retry: false,
      staleTime: Infinity,
      gcTime: 0,
    }),
  downloadPdf: (slug: string) =>
    mutationOptions({
      mutationFn: async (input: { token: string; code?: string }) =>
        (await publicEvents.downloadPdf(slug, input.token, input.code)).data,
      gcTime: 0,
    }),
  updateRsvp: (slug: string) =>
    mutationOptions({
      mutationFn: async (input: { token: string; rsvp_status: Exclude<RSVPStatus, 'pending'> }) =>
        (await publicEvents.updateRsvp(slug, input.token, input.rsvp_status)).data.data,
      gcTime: 0,
    }),
  cancelTicket: (slug: string) =>
    mutationOptions({
      mutationFn: async (token: string) => (await publicEvents.cancelTicket(slug, token)).data.data,
      onSettled: () => {
        void getQueryClient().invalidateQueries({ queryKey: publicKey })
      },
      gcTime: 0,
    }),
  joinWaitlist: (slug: string) =>
    mutationOptions({
      mutationFn: async (body: WaitlistJoinRequest) =>
        (await publicEvents.joinWaitlist(slug, body)).data.data,
      onSettled: () => {
        void getQueryClient().invalidateQueries({ queryKey: publicKey })
      },
      gcTime: 0,
    }),
  previewWaitlistOffer: (slug: string, token: string) =>
    queryOptions({
      queryKey: ['waitlist-offer', slug, token],
      queryFn: async () => (await publicEvents.previewWaitlistOffer(slug, token)).data.data,
      retry: false,
      staleTime: Infinity,
      gcTime: 0,
    }),
  claimWaitlistOffer: (slug: string) =>
    mutationOptions({
      mutationFn: async (token: string) =>
        (await publicEvents.claimWaitlistOffer(slug, token)).data.data,
      onSettled: () => {
        void getQueryClient().invalidateQueries({ queryKey: publicKey })
      },
      gcTime: 0,
    }),
  previewInvite: (slug: string) =>
    mutationOptions({
      mutationFn: async (body: { code?: string; token?: string }) => {
        const { data } = await publicEvents.previewInvite(slug, body)
        if (!data.data) throw new Error(data.message ?? 'Undangan tidak valid.')
        return data.data
      },
      retry: false,
      gcTime: 0,
    }),
}
