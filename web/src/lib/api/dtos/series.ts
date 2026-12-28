import z from 'zod'

import { requiredString } from '@/lib/validation'

export const EventSeriesFormSchema = z.object({
  slug: z.string().trim().max(80, 'Slug maksimal 80 karakter'),
  title: requiredString('Judul seri kajian').max(250),
  description: z.string().trim().max(1000, 'Deskripsi maksimal 1000 karakter'),
  syllabus: z.string().trim().max(10000, 'Silabus maksimal 10.000 karakter').optional(),
  is_public: z.boolean().optional(),
  certificate_threshold_percent: z.coerce
    .number()
    .int('Ambang harus berupa angka bulat')
    .min(1, 'Minimal 1%')
    .max(100, 'Maksimal 100%'),
  certificate_enabled: z.boolean(),
  certificate_signer_name: z.string().trim().max(150, 'Nama penanda tangan maksimal 150 karakter'),
  certificate_signer_title: z.string().trim().max(150, 'Jabatan maksimal 150 karakter'),
  theme_color: z.string().trim().max(20, 'Warna tema maksimal 20 karakter'),
})

export type EventSeriesFormDto = z.infer<typeof EventSeriesFormSchema>

export type SeriesRecurrenceFrequency = 'weekly' | 'monthly'

export interface SeriesEventCompletionDto {
  completed: boolean
  expected_updated_at?: string
}

export interface SeriesRecurrenceRequestDto {
  source_event_id: string
  frequency: SeriesRecurrenceFrequency
  interval: number
  count: number
}

export interface SeriesRecurrenceCommitDto extends SeriesRecurrenceRequestDto {
  preview_hash: string
}

export interface SeriesMatrixParams {
  search?: string
  event_id?: string
  status?: string
  limit?: number
  offset?: number
}
