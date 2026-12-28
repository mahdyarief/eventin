import { queryOptions, mutationOptions } from '@tanstack/react-query'
import { getQueryClient } from '@/lib/providers/react-query'
import type {
  CheckInAuditFilter,
  CheckInCorrectionInput,
  CheckInRequest,
  MealRedemptionRequest,
  ScanLogFilter,
  StaffAssignInput,
} from '../models/admin-event'
import type { VolunteerInput, VolunteerShiftInput } from '../models/volunteer'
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
  staff: (id: string) =>
    queryOptions({
      queryKey: [...key, 'staff', id],
      enabled: Boolean(id),
      queryFn: async () => (await adminEvents.listStaff(id)).data.data ?? [],
    }),
  assign: (id: string) =>
    mutationOptions({
      mutationFn: (body: StaffAssignInput) => adminEvents.assign(id, body),
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'staff', id] })
        refreshAttendance()
      },
    }),
  volunteers: (id: string) =>
    queryOptions({
      queryKey: [...key, 'volunteers', id],
      enabled: Boolean(id),
      queryFn: async () => (await adminEvents.volunteers(id)).data.data ?? [],
    }),
  createVolunteer: (id: string) =>
    mutationOptions({
      mutationFn: (body: VolunteerInput) => adminEvents.createVolunteer({ id, body }),
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteers', id] })
      },
    }),
  updateVolunteer: (id: string) =>
    mutationOptions({
      mutationFn: ({ volunteerId, body }: { volunteerId: string; body: VolunteerInput }) =>
        adminEvents.updateVolunteer({ id, volunteerId, body }),
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteers', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteer-shifts', id] })
      },
    }),
  deleteVolunteer: (id: string) =>
    mutationOptions({
      mutationFn: (volunteerId: string) => adminEvents.deleteVolunteer({ id, volunteerId }),
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteers', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteer-shifts', id] })
      },
    }),
  volunteerShifts: (id: string) =>
    queryOptions({
      queryKey: [...key, 'volunteer-shifts', id],
      enabled: Boolean(id),
      queryFn: async () => (await adminEvents.volunteerShifts(id)).data.data ?? [],
    }),
  createVolunteerShift: (id: string) =>
    mutationOptions({
      mutationFn: (body: VolunteerShiftInput) => adminEvents.createVolunteerShift({ id, body }),
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteer-shifts', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteers', id] })
      },
    }),
  updateVolunteerShift: (id: string) =>
    mutationOptions({
      mutationFn: ({ shiftId, body }: { shiftId: string; body: VolunteerShiftInput }) =>
        adminEvents.updateVolunteerShift({ id, shiftId, body }),
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteer-shifts', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteers', id] })
      },
    }),
  deleteVolunteerShift: (id: string) =>
    mutationOptions({
      mutationFn: (shiftId: string) => adminEvents.deleteVolunteerShift({ id, shiftId }),
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteer-shifts', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'volunteers', id] })
      },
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
  downloadBadges: () =>
    mutationOptions({
      mutationFn: async (id: string) => (await adminEvents.badgesPdf(id)).data,
    }),
  downloadAttendeeBadge: () =>
    mutationOptions({
      mutationFn: async ({ id, registrationId }: { id: string; registrationId: string }) =>
        (await adminEvents.attendeeBadgePdf(id, registrationId)).data,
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
  scanLogs: (id: string, filter: ScanLogFilter) =>
    queryOptions({
      queryKey: [...key, 'scan-logs', id, filter],
      enabled: Boolean(id),
      queryFn: async () =>
        (await adminEvents.scanLogs(id, filter)).data.data ?? {
          items: [],
          total: 0,
          limit: filter.limit ?? 25,
          offset: filter.offset ?? 0,
        },
    }),
  checkInAuditLogs: (id: string, filter: CheckInAuditFilter) =>
    queryOptions({
      queryKey: [...key, 'checkin-audit', id, filter],
      enabled: Boolean(id),
      queryFn: async () =>
        (await adminEvents.checkInAuditLogs(id, filter)).data.data ?? {
          items: [],
          total: 0,
          limit: filter.limit ?? 25,
          offset: filter.offset ?? 0,
        },
    }),
  checkOut: (id: string) =>
    mutationOptions({
      mutationFn: async (body: {
        registration_id?: string
        code?: string
        token?: string
        gate?: string
        reason?: string
      }) => {
        const { data } = await adminEvents.checkOut(id, body)
        if (!data.data) throw new Error(data.message ?? 'Gagal mencatat check-out.')
        return data.data
      },
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'scan-logs', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'checkin-audit', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'checkin-search', id] })
        void getQueryClient().invalidateQueries({ queryKey: ['attendees', id] })
        refreshAttendance()
      },
    }),
  correctCheckIn: (id: string) =>
    mutationOptions({
      mutationFn: async (input: CheckInCorrectionInput) => {
        const { data } = await adminEvents.correctCheckIn(id, input)
        if (!data.data) throw new Error(data.message ?? 'Gagal menyimpan koreksi check-in.')
        return data.data
      },
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'scan-logs', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'checkin-audit', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'checkin-search', id] })
        void getQueryClient().invalidateQueries({ queryKey: ['attendees', id] })
        refreshAttendance()
      },
    }),
  reports: (id: string) =>
    queryOptions({
      queryKey: [...key, 'reports', id],
      enabled: Boolean(id),
      refetchInterval: 30_000,
      queryFn: async () => {
        const { data } = await adminEvents.reports(id)
        if (!data.data) throw new Error(data.message ?? 'Laporan acara tidak tersedia.')
        return data.data
      },
    }),
  monitor: (id: string, refetchInterval: number | false = 10_000) =>
    queryOptions({
      queryKey: [...key, 'monitor', id],
      enabled: Boolean(id),
      refetchInterval,
      queryFn: async () => {
        const { data } = await adminEvents.monitor(id)
        if (!data.data) throw new Error(data.message ?? 'Monitor kehadiran tidak tersedia.')
        return data.data
      },
    }),
  consumption: (id: string) =>
    queryOptions({
      queryKey: [...key, 'consumption', id],
      enabled: Boolean(id),
      refetchInterval: 20_000,
      queryFn: async () => {
        const { data } = await adminEvents.consumption(id)
        if (!data.data) throw new Error(data.message ?? 'Rekap konsumsi tidak tersedia.')
        return data.data
      },
    }),
  mealRedemptions: (id: string, params?: { limit?: number; offset?: number }) =>
    queryOptions({
      queryKey: [...key, 'meal-redemptions', id, params?.limit ?? 25, params?.offset ?? 0],
      enabled: Boolean(id),
      refetchInterval: 20_000,
      queryFn: async () => {
        const { data } = await adminEvents.mealRedemptions(id, params)
        if (!data.data)
          throw new Error(data.message ?? 'Riwayat penukaran konsumsi tidak tersedia.')
        return data.data
      },
    }),
  redeemMeal: (id: string) =>
    mutationOptions({
      mutationFn: async (request: MealRedemptionRequest) => {
        const { data } = await adminEvents.redeemMeal(id, request)
        if (!data.data) throw new Error(data.message ?? 'Penukaran konsumsi tidak dapat diproses.')
        return data.data
      },
      networkMode: 'always',
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'meal-redemptions', id] })
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'consumption', id] })
      },
      gcTime: 0,
    }),
  downloadOfflineManifest: (id: string) =>
    mutationOptions({
      mutationFn: async () => {
        const { data } = await adminEvents.offlineManifest(id)
        if (!data.data) throw new Error(data.message ?? 'Data offline tidak dapat diunduh.')
        return data.data
      },
      gcTime: 0,
    }),
  checkIn: (id: string) =>
    mutationOptions({
      mutationFn: async (request: CheckInRequest) => {
        const { data } = await adminEvents.checkIn(id, request)
        if (!data.data) throw new Error(data.message ?? 'Tiket tidak dapat diverifikasi.')
        return data.data
      },
      networkMode: 'always',
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'scan-logs', id] })
        refreshAttendance()
      },
      onError: () => {
        void getQueryClient().invalidateQueries({ queryKey: [...key, 'scan-logs', id] })
      },
      gcTime: 0,
    }),
}
