import { Info, Ticket } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { useRouter } from '@tanstack/react-router'
import { useEffect, useRef, useState } from 'react'

import { GoogleIcon } from '@/components/block/auth/google-icon'
import SiteLogo from '@/components/block/common/site-logo'
import { Button } from '@/components/ui/button'
import { Field, FieldDescription, FieldGroup } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Separator } from '@/components/ui/separator'
import { useAppForm } from '@/hooks/form'
import { useTextForm } from '@/hooks/use-text-form'
import { SignInSchema } from '@/lib/api/dtos/auth/schema'
import { queries } from '@/lib/api/queries'
import { useOrganizer } from '@/lib/api/queries/organizer'
import {
  OAuthUnavailableError,
  exchangeSessionForTokens,
  signInWithEmail,
  signOut,
  signUpMember,
  startGoogleSignIn,
} from '@/lib/auth/email-auth'
import { getSession } from '@/lib/auth/handler'
import { authenticatedRedirectPath, canAccessAdmin } from '@/lib/permissions'
import { cn } from '@/lib/utils'

export default function LoginForm({ className, admin }: { className: string; admin: boolean }) {
  const options = useQuery({ ...queries.auth.memberOptions, enabled: !admin })
  const [register, setRegister] = useState(false)
  const memberTitle = register ? 'Daftar member' : 'Masuk member'
  const [sent, setSent] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [googleUnavailable, setGoogleUnavailable] = useState(false)
  const profile = useOrganizer()
  const router = useRouter()
  const [isLoading, setIsLoading] = useState(false)
  const [isGoogleLoading, setIsGoogleLoading] = useState(false)
  const oauthHandled = useRef(false)

  const emailVerificationUnavailable =
    !admin && !options.isLoading && !options.isError && options.data?.signup_enabled === false
  const showGoogleButton =
    !admin &&
    !options.isLoading &&
    !options.isError &&
    options.data?.google_enabled === true &&
    !googleUnavailable

  useEffect(() => {
    if (admin || oauthHandled.current) return
    const params = new URLSearchParams(window.location.search)
    const oauth = params.get('oauth')
    const oauthError = params.get('error')
    if (!oauth && !oauthError) return

    oauthHandled.current = true
    window.history.replaceState({}, '', window.location.pathname)

    if (oauthError) {
      setError('Login Google dibatalkan atau gagal. Silakan coba lagi.')
      return
    }

    if (oauth === 'google') {
      setIsGoogleLoading(true)
      setError('')
      exchangeSessionForTokens()
        .then(() => getSession())
        .then(async (session) => {
          if (!session) {
            setError('Sesi Google gagal dimuat. Silakan masuk kembali.')
            return
          }
          if (session.user.is_superuser) {
            await signOut()
            setError('Gunakan halaman /admin untuk akun administrator.')
            return
          }
          await router.navigate({ to: '/member', replace: true })
        })
        .catch(() => {
          setError('Sesi Google gagal dimuat. Silakan coba lagi.')
        })
        .finally(() => {
          setIsGoogleLoading(false)
        })
    }
  }, [admin, router])

  const handleGoogleSignIn = async () => {
    setIsGoogleLoading(true)
    setError('')
    setNotice('')
    setSent(false)
    try {
      await startGoogleSignIn()
    } catch (err) {
      if (err instanceof OAuthUnavailableError) {
        setGoogleUnavailable(true)
        setNotice(
          'Login dengan Google belum diaktifkan pada server ini. Silakan masuk menggunakan email dan kata sandi.',
        )
      } else {
        setError('Gagal menghubungkan ke Google. Periksa koneksi Anda lalu coba lagi.')
      }
      setIsGoogleLoading(false)
    }
  }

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
        if (!session || (admin ? !canAccessAdmin(session.user) : session.user.is_superuser)) {
          await signOut()
          const wrongPortal = admin
            ? 'Akun ini belum memiliki akses panitia. Gunakan halaman masuk member.'
            : 'Gunakan halaman /admin untuk akun administrator.'
          setError(session ? wrongPortal : 'Profil gagal dimuat. Silakan masuk kembali.')
          return
        }
        await router.navigate({ to: authenticatedRedirectPath(session.user, admin), replace: true })
      } catch {
        setError('Gagal masuk. Periksa email, kata sandi, dan status verifikasi akun.')
      } finally {
        setIsLoading(false)
      }
    },
  })

  const signup = useTextForm({ name: '', email: '', password: '' }, async (data) => {
    setIsLoading(true)
    setError('')
    try {
      const email = data.email.trim().toLowerCase()
      await signUpMember({
        name: data.name.trim(),
        email,
        password: data.password,
      })
      form.setFieldValue('email', email)
      form.setFieldValue('password', '')
      signup.reset()
      setSent(true)
      setRegister(false)
    } catch {
      setError('Pendaftaran gagal. Periksa isian atau masuk jika sudah memiliki akun.')
    } finally {
      setIsLoading(false)
    }
  })
  return (
    <div className={cn('flex flex-col gap-6', className)}>
      <FieldGroup>
        <div className="flex flex-col items-center gap-2 text-center">
          <SiteLogo className="h-20 max-w-full">
            <div className="bg-primary text-primary-foreground flex size-10 items-center justify-center rounded-lg">
              <Ticket className="size-6" />
            </div>
          </SiteLogo>
          <h1 className="text-xl font-bold">{admin ? 'Masuk admin' : memberTitle}</h1>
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
        {notice && (
          <div
            role="status"
            className="flex items-start gap-2.5 rounded-lg border border-border bg-muted/60 px-3.5 py-3 text-sm text-muted-foreground"
          >
            <Info className="mt-0.5 size-4 shrink-0" />
            <p className="leading-relaxed">{notice}</p>
          </div>
        )}
        {sent && (
          <p role="status" className="text-sm text-center">
            Buka tautan verifikasi di email Anda sebelum masuk. Jika tidak ada di kotak masuk,
            periksa folder spam.
          </p>
        )}
        {emailVerificationUnavailable && (
          <div
            role="note"
            className="flex items-start gap-2.5 rounded-lg border border-border bg-muted/60 px-3.5 py-3 text-sm text-muted-foreground"
          >
            <Info className="mt-0.5 size-4 shrink-0" />
            <div className="space-y-1 leading-relaxed">
              <p className="font-medium text-foreground">Layanan verifikasi email belum aktif</p>
              <p>
                Pendaftaran akun member baru sementara belum tersedia karena email verifikasi belum
                dikonfigurasi. Anda tetap dapat mendaftar acara langsung sebagai tamu atau
                menghubungi panitia jika memerlukan bantuan akses.
              </p>
            </div>
          </div>
        )}
        {showGoogleButton && (
          <>
            <Button
              type="button"
              variant="outline"
              className="w-full"
              disabled={isLoading || isGoogleLoading}
              onClick={handleGoogleSignIn}
            >
              <GoogleIcon className="size-4" />
              {isGoogleLoading ? 'Menghubungkan ke Google…' : 'Lanjutkan dengan Google'}
            </Button>
            <div className="flex items-center gap-3 text-xs text-muted-foreground">
              <Separator className="flex-1" />
              <span>atau</span>
              <Separator className="flex-1" />
            </div>
          </>
        )}
        {register ? (
          <form className="grid gap-5" onSubmit={signup.onSubmit}>
            <label className="grid gap-2 text-sm">
              Nama lengkap
              <Input
                {...signup.field('name')}
                autoComplete="name"
                required
                maxLength={120}
                pattern=".*\S.*"
              />
            </label>
            <label className="grid gap-2 text-sm">
              Email
              <Input {...signup.field('email')} type="email" autoComplete="email" required />
            </label>
            <label className="grid gap-2 text-sm">
              Kata sandi
              <Input
                {...signup.field('password')}
                type="password"
                autoComplete="new-password"
                minLength={8}
                maxLength={128}
                placeholder="Minimal 8 karakter"
                required
              />
            </label>
            <Button type="submit" disabled={isLoading || isGoogleLoading}>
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
              <Button type="submit" disabled={isLoading || isGoogleLoading}>
                {isLoading ? 'Memeriksa akun…' : 'Masuk'}
              </Button>
            </Field>
          </form>
        )}
        {!admin && options.data?.signup_enabled && (
          <Button
            type="button"
            variant="ghost"
            disabled={isLoading || isGoogleLoading}
            onClick={() => {
              signup.reset()
              setRegister(!register)
              setError('')
              setNotice('')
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
