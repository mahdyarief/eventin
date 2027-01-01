import { ArrowRight, LogOut, QrCode } from 'lucide-react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate, useSearch } from '@tanstack/react-router'
import { useState } from 'react'

import { LoadingState } from '@/components/block/common/loading-state'
import { Button } from '@/components/ui/button'
import { memberQueries, type MemberTicket } from '@/lib/api/queries/member'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { signOut } from '@/lib/auth/email-auth'
import { formatEventSchedule } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'

import { DeleteAccountSection } from './DeleteAccountSection'
import { MemberSeriesSection } from './MemberSeriesSection'
import { PublicShell } from './public-shell'
import { TicketView } from './ticket-view'
import { TicketHolderInfoBox } from './TicketHolderInfoBox'
import { usePublicUser } from './use-public-user'

const outlineButtonClass =
  'h-auto rounded-xl border-border bg-card px-4 py-2.5 text-sm font-bold text-foreground hover:bg-accent'

export function MemberPage() {
  const user = usePublicUser()
  const organizer = useOrganizer()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const search = useSearch({ from: '/member/' })
  const tickets = useQuery(memberQueries.tickets(user?.id ?? ''))
  const [leaving, setLeaving] = useState(false)
  async function logout() {
    setLeaving(true)
    queryClient.clear()
    await signOut()
    await navigate({ to: '/sign-in', replace: true })
  }
  const active = tickets.data?.filter((ticket) => !ticket.revoked && !ticket.checked_at) ?? []
  const history = tickets.data?.filter((ticket) => ticket.revoked || ticket.checked_at) ?? []
  const forbidden =
    (tickets.error as { response?: { status: number } } | null)?.response?.status === 403

  function renderTickets() {
    if (tickets.isPending) return <LoadingState label="Memuat tiket…" />
    if (tickets.isError)
      return (
        <div className="space-y-4 py-10 text-center">
          <p role="alert">
            {forbidden
              ? 'Verifikasi email akun Anda untuk melihat tiket.'
              : 'Tiket gagal dimuat. Periksa koneksi internet Anda.'}
          </p>
          <Button
            type="button"
            variant="outline"
            className={outlineButtonClass}
            onClick={() => void tickets.refetch()}
          >
            Coba lagi
          </Button>
        </div>
      )
    if (tickets.data.length === 0)
      return (
        <p className="py-12 text-center">
          Belum ada tiket untuk email ini. Gunakan email akun saat mendaftar acara.
        </p>
      )
    return (
      <>
        <TicketGroup title="Tiket aktif" tickets={active.reverse()} />
        <TicketGroup title="Riwayat" tickets={history} />
      </>
    )
  }
  return (
    <PublicShell
      accountAction={
        <Button
          type="button"
          variant="outline"
          className={outlineButtonClass}
          onClick={logout}
          disabled={leaving}
        >
          <LogOut size={18} aria-hidden />
          Keluar
        </Button>
      }
    >
      <title>{'Tiket saya · ' + organizer.app_name}</title>
      <section className="flex flex-wrap items-center justify-between gap-5 rounded-3xl bg-primary-deep p-6 text-white md:p-9">
        <div className="min-w-0 wrap-anywhere">
          <h1 className="text-3xl font-extrabold tracking-tight sm:text-4xl">Tiket saya</h1>
          <p className="mt-4 font-bold">{user?.name}</p>
          <p className="text-sm text-accent">{user?.email}</p>
        </div>
        <div className="flex flex-wrap items-center gap-4">
          {user?.can_manage && (
            <Link to="/dashboard" className="font-bold hover:underline">
              Panel panitia
            </Link>
          )}
          <Button asChild variant="outline" className={outlineButtonClass}>
            <Link to="/">
              Jelajahi acara <ArrowRight size={18} aria-hidden />
            </Link>
          </Button>
        </div>
      </section>
      <MemberSeriesSection
        userId={user?.id ?? ''}
        selectedSeriesId={search.series}
        selectedPersonRef={search.person}
        onSelectDetail={(series, person) =>
          void navigate({ to: '/member', search: { series, person } })
        }
        onClearDetail={() =>
          void navigate({ to: '/member', search: { series: undefined, person: undefined } })
        }
      />
      {renderTickets()}
      {user?.email && <DeleteAccountSection email={user.email} />}
    </PublicShell>
  )
}

function TicketGroup({ title, tickets }: { title: string; tickets: MemberTicket[] }) {
  if (!tickets.length) return null
  return (
    <section className="mt-9">
      <h2 className="mb-4 text-2xl font-extrabold tracking-tight">{title}</h2>
      <ul className="grid items-start gap-4 md:grid-cols-2">
        {tickets.map((ticket, index) => (
          <TicketCard
            key={ticket.registration_id ?? ticket.event.id + '-' + index}
            ticket={ticket}
          />
        ))}
      </ul>
    </section>
  )
}

function TicketCard({ ticket }: { ticket: MemberTicket }) {
  const { event, checked_at, revoked } = ticket
  const [confirm, setConfirm] = useState(false)
  const replacement = useMutation(memberQueries.replace(event.slug, ticket.registration_id))
  const attendance =
    checked_at &&
    new Date(checked_at).toLocaleString('id-ID', {
      timeZone: event.timezone,
      dateStyle: 'medium',
      timeStyle: 'short',
    })

  function renderTicketStatus() {
    if (revoked) return <p className="font-bold text-destructive">Tiket dicabut</p>
    if (attendance) return <p className="font-bold text-primary">Hadir · {attendance}</p>
    if (replacement.data) return <TicketView ticket={replacement.data} />
    if (confirm)
      return (
        <div className="space-y-3 rounded-xl bg-muted/50 p-4">
          <p className="text-sm">
            Ganti tiket untuk acara ini? QR dan kode masuk lama langsung kedaluwarsa setelah tiket
            baru terbit.
          </p>
          {replacement.isError && (
            <p role="alert" className="text-sm text-destructive">
              Penggantian gagal. Periksa koneksi dan pastikan tiket masih aktif.
            </p>
          )}
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              className="h-auto rounded-xl bg-primary px-4 py-2.5 text-sm font-bold text-primary-foreground hover:bg-primary/90"
              disabled={replacement.isPending}
              onClick={() => replacement.mutate()}
            >
              {replacement.isPending ? 'Memproses…' : 'Ya, terbitkan tiket baru'}
            </Button>
            <Button
              type="button"
              variant="outline"
              className={outlineButtonClass}
              disabled={replacement.isPending}
              onClick={() => {
                setConfirm(false)
                replacement.reset()
              }}
            >
              Batal
            </Button>
          </div>
        </div>
      )
    return (
      <Button
        type="button"
        variant="outline"
        className={outlineButtonClass}
        onClick={() => setConfirm(true)}
      >
        <QrCode size={18} aria-hidden />
        Ganti tiket QR
      </Button>
    )
  }
  return (
    <li className="min-w-0 space-y-4 rounded-2xl border border-border bg-card p-5 wrap-anywhere sm:p-7">
      <div>
        <p className="text-sm font-bold text-primary">{formatEventSchedule(event)}</p>
        <h3 className="mt-2 text-xl font-extrabold tracking-tight">
          <Link to="/e/$slug" params={{ slug: event.slug }} className="hover:underline">
            {event.title}
          </Link>
        </h3>
        <p className="mt-1 text-sm text-muted-foreground">
          {[event.location, event.gate, `HTM: ${formatPrice(event.price)}`]
            .filter(Boolean)
            .join(' · ')}
        </p>
        <p className="mt-3 font-bold">{ticket.name}</p>
      </div>
      {!revoked && <TicketHolderInfoBox info={event.ticket_holder_info} />}
      {renderTicketStatus()}
    </li>
  )
}
