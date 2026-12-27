import { IconTicket } from '@tabler/icons-react'
import { useRouter } from '@tanstack/react-router'
import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { queries } from '@/lib/api/queries'
import { getSession } from '@/lib/auth/handler'
import { signInWithEmail, signOut, signUpMember } from '@/lib/auth/email-auth'
import { Input } from '@/components/ui/input'

import { Button } from '@/components/ui/button'
import { Field, FieldDescription, FieldGroup } from '@/components/ui/field'
import { useAppForm } from '@/hooks/form'
import { SignInSchema } from '@/lib/api/dtos/auth/schema'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { cn } from '@/lib/utils'

export default function LoginForm({ className, admin }: { className: string; admin: boolean }) {
  const options = useQuery({ ...queries.auth.memberOptions, enabled: !admin })
  const [register, setRegister] = useState(false)
  const [sent, setSent] = useState(false)
  const [error, setError] = useState('')
  const profile = useOrganizer()
  const router = useRouter()
  const [isLoading, setIsLoading] = useState(false)

  const form = useAppForm({
    defaultValues: {
      email: '',
      password: '',
    },
    validators: {
      onSubmit: SignInSchema,
      onChange: SignInSchema,
    },
    onSubmit: async ({ value }) => {
      setIsLoading(true)
      setError('')
      setSent(false)
      try {
        await signInWithEmail(value)
        const session = await getSession()
        if (!session || (admin ? !session.user.can_manage : session.user.role === 'super_user')) {
          await signOut()
          setError(
            !session
              ? 'Profil gagal dimuat. Silakan masuk kembali.'
              : admin
                ? 'Akun ini belum memiliki akses panitia. Gunakan halaman masuk member.'
                : 'Gunakan halaman /admin untuk akun administrator.',
          )
          return
        }
        await router.navigate({ to: admin ? '/dashboard' : '/member', replace: true })
      } catch {
        setError('Gagal masuk. Periksa email, kata sandi, dan status verifikasi akun.')
      } finally {
        setIsLoading(false)
      }
    },
  })

  return (
    <div className={cn('flex flex-col gap-6', className)}>
      <FieldGroup>
        <div className="flex flex-col items-center gap-2 text-center">
          <div className="bg-primary text-primary-foreground flex size-10 items-center justify-center rounded-lg">
            <IconTicket className="size-6" />
          </div>
          <h1 className="text-xl font-bold">
            {admin ? 'Masuk admin' : register ? 'Daftar member' : 'Masuk member'}
          </h1>
          <FieldDescription className="text-center wrap-anywhere">
            {admin
              ? 'Untuk pengelola dan panitia ' + profile.app_name
              : 'Gunakan email yang sama dengan pendaftaran acara untuk melihat tiket Anda.'}
          </FieldDescription>
        </div>

        {error && (
          <p role="alert" className="text-sm text-destructive">
            {error}
          </p>
        )}
        {sent && (
          <p role="status" className="text-sm text-center">
            Buka tautan verifikasi di email Anda sebelum masuk.
          </p>
        )}
        {register ? (
          <form
            className="grid gap-5"
            onSubmit={async (e) => {
              e.preventDefault()
              const data = new FormData(e.currentTarget)
              setIsLoading(true)
              setError('')
              try {
                const email = String(data.get('email')).trim().toLowerCase()
                await signUpMember({
                  name: String(data.get('name')).trim(),
                  email,
                  password: String(data.get('password')),
                })
                form.setFieldValue('email', email)
                form.setFieldValue('password', '')
                setSent(true)
                setRegister(false)
              } catch {
                setError('Pendaftaran gagal. Periksa isian atau masuk jika sudah memiliki akun.')
              } finally {
                setIsLoading(false)
              }
            }}
          >
            <label className="grid gap-2 text-sm">
              Nama lengkap
              <Input name="name" autoComplete="name" required maxLength={120} pattern=".*\S.*" />
            </label>
            <label className="grid gap-2 text-sm">
              Email
              <Input name="email" type="email" autoComplete="email" required />
            </label>
            <label className="grid gap-2 text-sm">
              Kata sandi
              <Input
                name="password"
                type="password"
                autoComplete="new-password"
                minLength={8}
                maxLength={128}
                placeholder="Minimal 8 karakter"
                required
              />
            </label>
            <Button type="submit" disabled={isLoading}>
              {isLoading ? 'Mendaftarkan…' : 'Buat akun'}
            </Button>
          </form>
        ) : (
          <form
            className="flex flex-col gap-6"
            onSubmit={(e) => {
              e.preventDefault()
              form.handleSubmit()
            }}
          >
            <form.AppField
              name="email"
              children={(field) => (
                <field.TextField label="Email" placeholder="nama@contoh.id" asterisk />
              )}
            />

            <form.AppField
              name="password"
              children={(field) => (
                <field.PasswordField
                  label="Kata sandi"
                  placeholder="Masukkan kata sandi"
                  asterisk
                />
              )}
            />

            <Field>
              <Button type="submit" disabled={isLoading}>
                {isLoading ? 'Memeriksa akun…' : 'Masuk'}
              </Button>
            </Field>
          </form>
        )}
        {!admin && options.data?.signup_enabled && (
          <Button
            type="button"
            variant="ghost"
            disabled={isLoading}
            onClick={() => {
              setRegister(!register)
              setError('')
              setSent(false)
            }}
          >
            {register ? 'Sudah punya akun? Masuk' : 'Belum punya akun? Daftar member'}
          </Button>
        )}
      </FieldGroup>
    </div>
  )
}
