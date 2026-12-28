import { IconArrowRight, IconArrowLeft, IconTicket, IconRefresh } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import { useOrganizer } from '@/lib/api/queries/organizer'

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
  return (
    <div
      lang="id"
      className="min-h-svh bg-[#f9faf8] font-sans text-[#163a35] light-scope [color-scheme:light]"
    >
      <div className="mx-auto max-w-6xl px-5 pb-16 md:px-10">
        <header className="flex items-center justify-between py-5 md:py-7">
          <Link
            to="/"
            className="inline-flex min-w-0 items-center gap-2 wrap-anywhere text-2xl font-black tracking-[-0.055em]"
          >
            <span className="grid size-9 place-items-center rounded-xl bg-[#086451] text-white">
              <IconTicket aria-hidden className="-rotate-12" size={24} />
            </span>
            {profile.app_name}
          </Link>
          {accountAction ?? (
            <Link
              to={admin ? '/dashboard' : memberPath}
              className="inline-flex shrink-0 items-center gap-2 rounded-full border border-[#ccd9d3] bg-white px-4 py-2.5 text-sm font-bold hover:bg-[#edf5f1]"
            >
              {admin ? 'Panel panitia' : memberLabel} <IconArrowRight size={17} aria-hidden />
            </Link>
          )}
        </header>
        <main>
          {detail && (
            <Link
              to="/"
              className="mb-6 inline-flex items-center gap-2 text-sm font-bold text-[#176655] hover:underline"
            >
              <IconArrowLeft aria-hidden size={17} />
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
  if (pending)
    return (
      <p role="status" className="py-14 text-center text-[#536d66]">
        Memuat acara…
      </p>
    )
  return (
    <div className="space-y-4 py-14 text-center">
      <p role="alert">
        {missing
          ? 'Acara tidak ditemukan. Periksa kembali tautan acara.'
          : 'Acara gagal dimuat. Periksa koneksi internet Anda.'}
      </p>
      {!missing && (
        <button
          type="button"
          className="inline-flex cursor-pointer items-center gap-2 font-bold text-[#086451] hover:underline"
          onClick={retry}
        >
          <IconRefresh size={18} aria-hidden />
          Coba lagi
        </button>
      )}
    </div>
  )
}
