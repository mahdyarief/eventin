import z from 'zod'

import { requiredString } from '@/lib/validation'

export const SpeakerFormSchema = z.object({
  name: requiredString('Nama pemateri').max(250, 'Nama pemateri maksimal 250 karakter'),
  title: z.string().trim().max(150, 'Gelar maksimal 150 karakter'),
  bio: z.string().trim().max(1000, 'Profil singkat maksimal 1000 karakter'),
})

export type SpeakerFormDto = z.infer<typeof SpeakerFormSchema>
