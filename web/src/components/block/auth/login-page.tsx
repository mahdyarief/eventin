import { Link } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { lazy, Suspense } from 'react'

import { LoadingState } from '@/components/block/common/loading-state'
import ThemeToggle from '@/components/block/common/theme-toggle'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { heroImage } from '@/lib/hero-image'
import { hasStorefrontTheme } from '@/lib/storefront-theme'
import { cn } from '@/lib/utils'

const LoginForm = lazy(() => import('./login-form'))

export default function LoginPage({ admin = false }: { admin?: boolean }) {
  const profile = useOrganizer()
  const picture = heroImage(profile)
  // Theme colors are only validated on light surfaces, so a themed login is always light.
  const themed = hasStorefrontTheme(document)
  return (
    <main
      className={cn(
        'grid min-h-svh bg-background lg:grid-cols-2',
        themed && 'light-scope text-foreground [color-scheme:light]',
      )}
    >
      <title>{(admin ? 'Masuk admin · ' : 'Masuk member · ') + profile.app_name}</title>
      <aside className="light-scope relative hidden overflow-hidden bg-primary-deep lg:block">
        {picture && (
          <img className="absolute inset-0 size-full object-cover" src={picture} alt="" />
        )}
        <div className="absolute inset-0 flex items-end bg-linear-to-t from-primary-deep/90 to-transparent p-12">
          <p className="text-4xl font-bold tracking-tight text-primary-foreground wrap-anywhere">
            {profile.name || profile.app_name}
          </p>
        </div>
      </aside>
      <section className="relative flex items-center justify-center px-6 py-24">
        <div className="absolute inset-x-6 top-6 flex items-center justify-between">
          <Link to="/" className="inline-flex items-center gap-2 text-sm font-medium">
            <ArrowLeft size={18} />
            Agenda acara
          </Link>
          {!themed && <ThemeToggle />}
        </div>
        <Suspense fallback={<LoadingState label="Memuat formulir…" />}>
          <LoginForm admin={admin} className="w-full max-w-sm" />
        </Suspense>
      </section>
    </main>
  )
}
