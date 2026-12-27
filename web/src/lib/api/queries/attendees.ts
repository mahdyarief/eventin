import { mutationOptions, queryOptions } from '@tanstack/react-query'

import { getQueryClient } from '@/lib/providers/react-query'

import type { AttendeeBulkPayload, AttendeePayload, AttendeeStatusFilter } from '../models/attendee'
import { attendeesApi } from '../services/attendees'

const attendeeKey = (eventId: string) => ['event-attendees', eventId] as const
const directoryKey = ['attendee-directory'] as const

function refreshEventAttendees(eventId: string) {
  const client = getQueryClient()
  void client.invalidateQueries({ queryKey: attendeeKey(eventId) })
  void client.invalidateQueries({ queryKey: directoryKey })
  void client.invalidateQueries({ queryKey: ['manage-events'] })
}

export const attendeeQueries = {
  list: (eventId: string, q: string, status: AttendeeStatusFilter) =>
    queryOptions({
      queryKey: [...attendeeKey(eventId), { q, status }],
      queryFn: async () => (await attendeesApi.list(eventId, { q, status })).data.data ?? [],
    }),
  add: (eventId: string) =>
    mutationOptions({
      mutationFn: async (body: AttendeePayload) => {
        const { data } = await attendeesApi.add(eventId, body)
        if (!data.data) throw new Error(data.message ?? 'Peserta gagal ditambahkan.')
        return data.data
      },
      onSuccess: () => refreshEventAttendees(eventId),
    }),
  update: (eventId: string) =>
    mutationOptions({
      mutationFn: async ({
        registrationId,
        body,
      }: {
        registrationId: string
        body: AttendeePayload
      }) => {
        const { data } = await attendeesApi.update(eventId, registrationId, body)
        if (!data.data) throw new Error(data.message ?? 'Data peserta gagal diperbarui.')
        return data.data
      },
      onSuccess: () => refreshEventAttendees(eventId),
    }),
  revoke: (eventId: string) =>
    mutationOptions({
      mutationFn: async (registrationId: string) => {
        const { data } = await attendeesApi.revoke(eventId, registrationId)
        if (!data.data) throw new Error(data.message ?? 'Tiket gagal dicabut.')
        return data.data
      },
      onSuccess: () => refreshEventAttendees(eventId),
    }),
  resend: (eventId: string) =>
    mutationOptions({
      mutationFn: async (registrationId: string) => {
        const { data } = await attendeesApi.resend(eventId, registrationId)
        if (!data.data) throw new Error(data.message ?? 'Tiket gagal diterbitkan ulang.')
        return data.data
      },
      onSuccess: () => refreshEventAttendees(eventId),
    }),
  approve: (eventId: string) =>
    mutationOptions({
      mutationFn: async ({ registrationId, note }: { registrationId: string; note?: string }) => {
        const { data } = await attendeesApi.approve(eventId, registrationId, note)
        if (!data.data) throw new Error(data.message ?? 'Registrasi gagal disetujui.')
        return data.data
      },
      onSuccess: () => refreshEventAttendees(eventId),
    }),
  reject: (eventId: string) =>
    mutationOptions({
      mutationFn: async ({ registrationId, note }: { registrationId: string; note?: string }) => {
        const { data } = await attendeesApi.reject(eventId, registrationId, note)
        if (!data.data) throw new Error(data.message ?? 'Registrasi gagal ditolak.')
        return data.data
      },
      onSuccess: () => refreshEventAttendees(eventId),
    }),
  previewImport: (eventId: string) =>
    mutationOptions({
      mutationFn: async (file: File) => {
        const { data } = await attendeesApi.previewImport(eventId, file)
        if (!data.data) throw new Error(data.message ?? 'Pratinjau impor gagal dimuat.')
        return data.data
      },
    }),
  commitImport: (eventId: string) =>
    mutationOptions({
      mutationFn: async (file: File) => {
        const { data } = await attendeesApi.commitImport(eventId, file)
        if (!data.data) throw new Error(data.message ?? 'Impor peserta gagal diproses.')
        return data.data
      },
      onSuccess: () => refreshEventAttendees(eventId),
    }),
  bulk: (eventId: string) =>
    mutationOptions({
      mutationFn: async (body: AttendeeBulkPayload) => {
        const { data } = await attendeesApi.bulk(eventId, body)
        if (!data.data) throw new Error(data.message ?? 'Tindakan massal gagal diproses.')
        return data.data
      },
      onSuccess: () => refreshEventAttendees(eventId),
    }),
  directory: (params: { q: string; eventId?: string; limit: number; offset: number }) =>
    queryOptions({
      queryKey: [...directoryKey, params],
      queryFn: async () => {
        const { data } = await attendeesApi.directory(params)
        return (
          data.data ?? {
            items: [],
            total: 0,
            limit: params.limit,
            offset: params.offset,
          }
        )
      },
    }),
  history: (email: string) =>
    queryOptions({
      queryKey: [...directoryKey, 'history', email],
      queryFn: async () => {
        const { data } = await attendeesApi.history(email)
        if (!data.data) throw new Error(data.message ?? 'Riwayat jamaah gagal dimuat.')
        return data.data
      },
    }),
}
