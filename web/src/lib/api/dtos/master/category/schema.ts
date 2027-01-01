import z from 'zod'

import { requiredString } from '@/lib/validation'

export const CategoryFormSchema = z.object({
  name: requiredString('Nama kategori').max(100, 'Nama kategori maksimal 100 karakter'),
})

export type CategoryFormDto = z.infer<typeof CategoryFormSchema>
