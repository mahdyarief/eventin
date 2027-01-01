import z from 'zod'

import { requiredString } from '@/lib/validation'

export const SignInSchema = z.object({
  email: requiredString('Email').email('Masukkan alamat email yang valid'),
  password: requiredString('Kata sandi'),
})

export type SignInDto = z.infer<typeof SignInSchema>
