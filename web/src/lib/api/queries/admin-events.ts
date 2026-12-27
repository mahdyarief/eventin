import { queryOptions, mutationOptions } from '@tanstack/react-query'
import { getQueryClient } from '@/lib/providers/react-query'
import type { CheckInRequest, EventRole } from '../models/admin-event'
import { adminEvents } from '../services/admin-events'

const key = ['manage-events']
function refreshEvents() {
  void getQueryClient().invalidateQueries({ queryKey: key })
  void getQueryClient().invalidateQueries({ queryKey: ['public-events'] })
}
function refreshAttendance() {
  void getQueryClient().invalidateQueries({ queryKey: key })
}

export const adminEventQueries = {
  list: (userId?: string) =>
    queryOptions({
      queryKey: [...key, userId],
      enabled: Boolean(userId),
      refetchInterval: 20_000,
      retry: 1,
      queryFn: async () => (await adminEvents.list()).data.data ?? [],
    }),
  save: () =>
    mutationOptions({
      mutationFn: adminEvents.save,
      onSuccess: refreshEvents,
    }),
  uploadBanner: () =>
    mutationOptions({
      mutationFn: adminEvents.uploadBanner,
      onSuccess: refreshEvents,
    }),
  deleteBanner: () =>
    mutationOptions({
      mutationFn: adminEvents.deleteBanner,
      onSuccess: refreshEvents,
    }),
  cancel: () =>
    mutationOptions({
      mutationFn: adminEvents.cancel,
      onSuccess: refreshEvents,
    }),
  archive: () =>
    mutationOptions({
      mutationFn: adminEvents.archive,
      onSuccess: refreshEvents,
    }),
  duplicate: () =>
    mutationOptions({
      mutationFn: adminEvents.duplicate,
      onSuccess: refreshEvents,
    }),
  createRecurrences: () =>
    mutationOptions({
      mutationFn: adminEvents.createRecurrences,
      onSuccess: refreshEvents,
    }),
  remove: () =>
    mutationOptions({
      mutationFn: adminEvents.remove,
      onSuccess: refreshEvents,
    }),
  sessions: (id: string) =>
    queryOptions({
      queryKey: [...key, 'sessions', id],
      enabled: Boolean(id),
      queryFn: async () => (await adminEvents.sessions(id)).data.data ?? [],
    }),
  replaceSessions: (id: string) =>
    mutationOptions({
      mutationFn: adminEvents.replaceSessions,
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'sessions', id] })
        refreshEvents()
      },
    }),
  formFields: (id: string) =>
    queryOptions({
      queryKey: [...key, 'form-fields', id],
      enabled: Boolean(id),
      queryFn: async () => (await adminEvents.formFields(id)).data.data ?? [],
    }),
  replaceFormFields: (id: string) =>
    mutationOptions({
      mutationFn: adminEvents.replaceFormFields,
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'form-fields', id] })
        refreshEvents()
      },
    }),
  assign: (id: string) =>
    mutationOptions({
      mutationFn: (body: { email: string; role: EventRole }) => adminEvents.assign(id, body),
      onSuccess: refreshAttendance,
    }),
  download: () =>
    mutationOptions({
      mutationFn: async ({ id, format = 'csv' }: { id: string; format?: 'csv' | 'xlsx' }) =>
        (await adminEvents.attendees(id, format)).data,
    }),
  downloadTickets: () =>
    mutationOptions({
      mutationFn: async ({ id, format }: { id: string; format: 'pdf' | 'zip' }) => {
        const res =
          format === 'pdf' ? await adminEvents.ticketsPdf(id) : await adminEvents.ticketsQrZip(id)
        return res.data
      },
    }),
  waitlist: (id: string) =>
    queryOptions({
      queryKey: [...key, 'waitlist', id],
      enabled: Boolean(id),
      refetchInterval: 30_000,
      queryFn: async () => (await adminEvents.waitlist(id)).data.data ?? [],
    }),
  advanceWaitlist: (id: string) =>
    mutationOptions({
      mutationFn: async () => (await adminEvents.advanceWaitlist(id)).data.data,
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'waitlist', id] })
        refreshEvents()
      },
    }),
  invites: (id: string) =>
    queryOptions({
      queryKey: [...key, 'invites', id],
      enabled: Boolean(id),
      queryFn: async () => (await adminEvents.invites(id)).data.data ?? [],
    }),
  createInvite: (id: string) =>
    mutationOptions({
      mutationFn: async (body: {
        label: string
        code?: string
        max_uses: number
        expires_at?: string | null
      }) => {
        const { data } = await adminEvents.createInvite({ id, body })
        if (!data.data) throw new Error(data.message ?? 'Gagal membuat undangan.')
        return data.data
      },
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'invites', id] })
      },
    }),
  revokeInvite: (id: string) =>
    mutationOptions({
      mutationFn: async (inviteId: string) => {
        const { data } = await adminEvents.revokeInvite({ id, inviteId })
        if (!data.data) throw new Error(data.message ?? 'Gagal mencabut undangan.')
        return data.data
      },
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'invites', id] })
      },
    }),
  checkInSearch: (id: string, q: string) =>
    queryOptions({
      queryKey: [...key, 'checkin-search', id, q.trim()],
      enabled: Boolean(id && q.trim()),
      staleTime: 0,
      queryFn: async () => (await adminEvents.searchCheckInAttendees(id, q.trim())).data.data ?? [],
    }),
  checkIn: (id: string) =>
    mutationOptions({
      mutationFn: async (request: CheckInRequest) => {
        const { data } = await adminEvents.checkIn(id, request)
        if (!data.data) throw new Error(data.message ?? 'Tiket tidak dapat diverifikasi.')
        return data.data
      },
      networkMode: 'always',
      onSuccess: refreshAttendance,
      gcTime: 0,
    }),
}
