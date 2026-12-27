import { mutationOptions, queryOptions } from '@tanstack/react-query'

import { getQueryClient } from '@/lib/providers/react-query'
import type {
  EmailJob,
  EmailJobHistoryFilter,
  EmailJobStatus,
  EmailTemplateRequest,
  EventAnnouncementRequest,
} from '../models/email'
import { emailService } from '../services/email'

const defaultKey = ['email-template', 'default'] as const
const eventKey = (eventId: string) => ['email-template', 'event', eventId] as const
const jobsKey = (status?: EmailJobStatus) => ['email-jobs', 'global', status ?? 'all'] as const
const historyKey = (filter: EmailJobHistoryFilter) => ['email-jobs', 'history', filter] as const
const eventJobsKey = (eventId: string, status?: EmailJobStatus) =>
  ['email-jobs', 'event', eventId, status ?? 'all'] as const
const eventRemindersKey = (eventId: string) => ['event-reminders', eventId] as const

export const emailQueries = {
  defaultTemplate: () =>
    queryOptions({
      queryKey: defaultKey,
      queryFn: async ({ signal }) => (await emailService.getDefaultTemplate(signal)).data.data,
      staleTime: 60_000,
    }),
  saveDefaultTemplate: () =>
    mutationOptions({
      mutationFn: async (body: EmailTemplateRequest) =>
        (await emailService.saveDefaultTemplate(body)).data.data,
      onSuccess: (data) => {
        getQueryClient().setQueryData(defaultKey, data)
      },
    }),
  previewTemplate: () =>
    mutationOptions({
      mutationFn: async (body: EmailTemplateRequest) =>
        (await emailService.previewTemplate(body)).data.data,
    }),
  eventTemplate: (eventId: string) =>
    queryOptions({
      queryKey: eventKey(eventId),
      queryFn: async ({ signal }) =>
        (await emailService.getEventTemplate(eventId, signal)).data.data,
    }),
  saveEventTemplate: (eventId: string) =>
    mutationOptions({
      mutationFn: async (body: EmailTemplateRequest) =>
        (await emailService.saveEventTemplate(eventId, body)).data.data,
      onSuccess: (data) => {
        const client = getQueryClient()
        client.setQueryData(eventKey(eventId), data)
        void client.invalidateQueries({ queryKey: ['events'] })
      },
    }),
  jobs: (status?: EmailJobStatus) =>
    queryOptions({
      queryKey: jobsKey(status),
      queryFn: async ({ signal }) => (await emailService.listJobs(status, signal)).data.data,
    }),
  history: (filter: EmailJobHistoryFilter) =>
    queryOptions({
      queryKey: historyKey(filter),
      queryFn: async ({ signal }) => (await emailService.listHistory(filter, signal)).data.data,
    }),
  retryJob: () =>
    mutationOptions({
      mutationFn: async (jobId: string) => (await emailService.retryJob(jobId)).data.data,
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: ['email-jobs'] })
      },
    }),
  eventJobs: (eventId: string, status?: EmailJobStatus) =>
    queryOptions({
      queryKey: eventJobsKey(eventId, status),
      queryFn: async ({ signal }) =>
        (await emailService.listEventJobs(eventId, status, signal)).data.data,
    }),
  retryEventJob: (eventId: string) =>
    mutationOptions({
      mutationFn: async (jobId: string) =>
        (await emailService.retryEventJob(eventId, jobId)).data.data,
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: ['email-jobs'] })
      },
    }),
  retryAnyJob: () =>
    mutationOptions({
      mutationFn: async (job: EmailJob) =>
        job.event_id
          ? (await emailService.retryEventJob(job.event_id, job.id)).data.data
          : (await emailService.retryJob(job.id)).data.data,
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: ['email-jobs'] })
      },
    }),
  eventReminders: (eventId: string) =>
    queryOptions({
      queryKey: eventRemindersKey(eventId),
      queryFn: async ({ signal }) =>
        (await emailService.getEventReminders(eventId, signal)).data.data,
    }),
  syncEventReminders: (eventId: string) =>
    mutationOptions({
      mutationFn: async () => (await emailService.syncEventReminders(eventId)).data.data,
      onSuccess: (data) => {
        const client = getQueryClient()
        client.setQueryData(eventRemindersKey(eventId), data.status)
        void client.invalidateQueries({ queryKey: ['email-jobs'] })
      },
    }),
  sendEventAnnouncement: (eventId: string) =>
    mutationOptions({
      mutationFn: async (body: EventAnnouncementRequest) =>
        (await emailService.sendEventAnnouncement(eventId, body)).data.data,
      onSuccess: () => {
        void getQueryClient().invalidateQueries({ queryKey: ['email-jobs'] })
      },
    }),
}
