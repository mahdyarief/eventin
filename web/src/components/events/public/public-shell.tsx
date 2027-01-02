import { ArrowLeft, ArrowRight, RefreshCw, Ticket } from 'lucide-react'
import { Link } from '@tanstack/react-router'
import { useEffect, type ReactNode } from 'react'

import { LoadingState } from '@/components/block/common/loading-state'
import SiteLogo from '@/components/block/common/site-logo'
import { Button } from '@/components/ui/button'
import { useOrganizer } from '@/lib/api/queries/organizer'

import { PreviewBanner } from './storefront/PreviewBanner'
import { usePublicUser } from './use-public-user'

export function PublicShell({
  children,
  detail = false,
  accountAction,
}: {
  children: ReactNode
  detail?: boolean
  accountAction?: ReactNode
}) {
  const profile = useOrganizer()
  const user = usePublicUser()
  const admin = user?.is_superuser === true
  const memberPath = user ? '/member' : '/sign-in'
  const memberLabel = user ? 'Tiket saya' : 'Masuk member'
  useLightScopeForPortals()
  return (
    <div
      lang="id"
      className="min-h-svh bg-background font-sans text-foreground light-scope [color-scheme:light]"
    >
      <PreviewBanner />
      <div className="mx-auto max-w-6xl px-5 pb-16 md:px-10">
        <header className="flex items-center justify-between gap-2 py-4 md:py-6">
          <Link
            to="/"
            className="inline-flex min-h-11 min-w-0 items-center gap-2 rounded-lg wrap-anywhere text-2xl font-black tracking-[-0.055em] focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            <SiteLogo className="h-11 max-w-44 md:h-14 md:max-w-64">
              <span className="grid size-9 place-items-center rounded-xl bg-primary-deep text-primary-foreground">
                <Ticket aria-hidden className="-rotate-12" size={24} />
              </span>
              {profile.app_name}
            </SiteLogo>
          </Link>
          {accountAction ?? (
            <Link
              to={admin ? '/dashboard' : memberPath}
              className="inline-flex min-h-11 shrink-0 items-center gap-2 rounded-full border bg-card px-3 text-sm sm:px-4 font-bold hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
            >
              {admin ? 'Panel panitia' : memberLabel} <ArrowRight size={17} aria-hidden />
            </Link>
          )}
        </header>
        <main>
          {detail && (
            <Link
              to="/"
              className="mb-6 inline-flex items-center gap-2 text-sm font-bold text-primary hover:underline focus-visible:underline"
            >
              <ArrowLeft aria-hidden size={17} />
              Semua acara
            </Link>
          )}
          {children}
        </main>
      </div>
    </div>
  )
}

export function LoadState({
  pending,
  retry,
  missing = false,
}: {
  pending: boolean
  retry: () => void
  missing?: boolean
}) {
  if (pending) return <LoadingState label="Memuat acara…" />
  return (
    <div className="space-y-4 py-14 text-center">
      <p role="alert">
        {missing
          ? 'Acara tidak ditemukan. Periksa kembali tautan acara.'
          : 'Acara gagal dimuat. Periksa koneksi internet Anda.'}
      </p>
      {!missing && (
        <Button
          type="button"
          variant="ghost"
          className="min-h-11 font-bold text-primary"
          onClick={retry}
        >
          <RefreshCw size={18} aria-hidden />
          Coba lagi
        </Button>
      )}
    </div>
  )
}

// Radix portals (Dialog, Select, DropdownMenu) mount on <body>, outside this shell's
// wrapper, so scope <body> while a public page is shown to keep them light and lang="id".
function useLightScopeForPortals() {
  useEffect(() => {
    const { body } = document
    const lang = body.getAttribute('lang')
    body.classList.add('light-scope')
    body.setAttribute('lang', 'id')
    return () => {
      body.classList.remove('light-scope')
      if (lang === null) body.removeAttribute('lang')
      else body.setAttribute('lang', lang)
    }
  }, [])
}
