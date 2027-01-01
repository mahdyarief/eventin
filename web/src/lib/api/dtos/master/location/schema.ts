import z from 'zod'

import { isSafeGoogleMapsUrl, MAX_MAPS_URL_LENGTH } from '@/lib/maps-url'
import { requiredString } from '@/lib/validation'

export const LocationFormSchema = z.object({
  name: requiredString('Nama lokasi').max(250, 'Nama lokasi maksimal 250 karakter'),
  address: z.string().trim().max(500, 'Alamat maksimal 500 karakter'),
  default_gate: z.string().trim().max(150, 'Gerbang bawaan maksimal 150 karakter'),
  maps_url: z
    .string()
    .trim()
    .max(MAX_MAPS_URL_LENGTH, `Tautan Google Maps maksimal ${MAX_MAPS_URL_LENGTH} karakter`)
    .refine((value) => !value || isSafeGoogleMapsUrl(value), {
      message: 'Tautan harus berupa URL HTTPS Google Maps yang valid.',
    }),
})

export type LocationFormDto = z.infer<typeof LocationFormSchema>
