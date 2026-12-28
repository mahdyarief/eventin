import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import { useEventDraft } from '@/hooks/use-event-draft'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { queries } from '@/lib/api/queries'
import { formatDraftTime } from '@/lib/event-draft-storage'

import EventForm, { type EventSaveIntent } from './EventForm'
import { EventDraftStatus } from './EventDraftStatus'

export function EventCreatePage() {
  const profile = useQuery(queries.auth.profile())
  const userId = profile.data?.data?.id

  return (
    <main className="mx-auto grid w-full max-w-6xl min-w-0 gap-5 py-3 md:px-5 md:py-6">
      <Button asChild variant="ghost" size="sm" className="w-fit">
        <Link to="/dashboard">
          <ArrowLeft />
          Kembali ke acara
        </Link>
      </Button>
      {profile.error && (
        <p
          role="alert"
          className="rounded-lg border border-destructive p-4 text-sm text-destructive"
        >
          {axiosErrorMessage(profile.error)}
        </p>
      )}
      {!profile.error && !userId && <p role="status">Memuat akun…</p>}
      {/* Keyed by account so a different user never sees, or overwrites, another's draft. */}
      {userId && <EventCreateEditor key={userId} userId={userId} />}
    </main>
  )
}

type DraftChoice = 'ask' | 'resume' | 'fresh'

function EventCreateEditor({ userId }: { userId: string }) {
  const draft = useEventDraft(userId)
  const navigate = useNavigate()
  const [choice, setChoice] = useState<DraftChoice>(draft.stored ? 'ask' : 'fresh')
  const [formKey, setFormKey] = useState(0)
  const [serverSaved, setServerSaved] = useState(false)

  function discard() {
    draft.clear()
    setChoice('fresh')
    setFormKey((key) => key + 1)
  }

  function handleSaved(saved: ManagedEvent, intent: EventSaveIntent) {
    // The server now holds the event, so the local copy must not be offered again.
    draft.clear()
    if (intent === 'stay') {
      setServerSaved(true)
      return
    }
    void navigate({ to: '/events/$eventId', params: { eventId: saved.id }, replace: true })
  }

  return (
    <>
      <header className="flex min-w-0 flex-wrap items-end justify-between gap-3">
        <div className="min-w-0">
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Buat acara</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Atur jadwal, lokasi, dan kuota peserta.
          </p>
        </div>
        {choice !== 'ask' && (
          <EventDraftStatus
            status={draft.status}
            savedAt={draft.savedAt}
            serverSaved={serverSaved}
            onRetry={draft.retry}
            onDiscard={discard}
          />
        )}
      </header>

      {choice === 'ask' && draft.stored && (
        <section className="grid gap-3 rounded-xl border bg-card p-5">
          <h2 className="font-medium">Lanjutkan draf sebelumnya?</h2>
          <p className="text-sm text-muted-foreground">
            Ada isian acara yang tersimpan di perangkat ini pukul{' '}
            {formatDraftTime(draft.stored.savedAt)}.
          </p>
          <div className="flex flex-wrap gap-2">
            <Button onClick={() => setChoice('resume')}>Lanjutkan draf</Button>
            <Button variant="outline" onClick={discard}>
              Buang draf
            </Button>
          </div>
        </section>
      )}

      {choice !== 'ask' && (
        <div className="min-w-0 rounded-xl border bg-card">
          <EventForm
            key={formKey}
            draft={choice === 'resume' ? draft.stored?.snapshot : undefined}
            onSnapshotChange={serverSaved ? undefined : draft.schedule}
            onSaved={handleSaved}
          />
        </div>
      )}
    </>
  )
}
