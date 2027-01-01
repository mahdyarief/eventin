import { useMutation, useQuery } from '@tanstack/react-query'
import { BellRing, Megaphone, RefreshCw, Send } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { LoadingState } from '@/components/block/common/loading-state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { emailQueries } from '@/lib/api/queries/email'

function formatEventZoneTime(value: string | null | undefined, timeZone: string) {
  if (!value) return '—'
  return new Date(value).toLocaleString('id-ID', {
    timeZone,
    dateStyle: 'medium',
    timeStyle: 'short',
  })
}

export function EventCommsPanel({ eventId }: { eventId: string }) {
  const remindersQuery = useQuery(emailQueries.eventReminders(eventId))
  const syncReminders = useMutation(emailQueries.syncEventReminders(eventId))
  const sendAnnouncement = useMutation(emailQueries.sendEventAnnouncement(eventId))

  const [subject, setSubject] = useState('')
  const [message, setMessage] = useState('')

  const status = remindersQuery.data
  const activeCount = status?.active_attendees ?? 0

  function handleSync() {
    if (syncReminders.isPending) return
    syncReminders.mutate(undefined, {
      onSuccess: (res) => {
        toast.success(
          `Pengingat disinkronkan: ${res.inserted} baru, ${res.updated} diperbarui, ${res.deleted} dihapus.`,
        )
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  function handleAnnouncementSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (sendAnnouncement.isPending) return
    const cleanSubject = subject.trim()
    const cleanMessage = message.trim()
    if (!cleanSubject || !cleanMessage) {
      toast.error('Subjek dan isi pengumuman wajib diisi.')
      return
    }
    sendAnnouncement.mutate(
      { subject: cleanSubject, message: cleanMessage },
      {
        onSuccess: (res) => {
          setSubject('')
          setMessage('')
          toast.success(
            `Pengumuman masuk antrean untuk ${res.queued} peserta aktif (${res.skipped} dilewati).`,
          )
        },
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  return (
    <div className="grid min-w-0 gap-6">
      <section className="grid gap-3 rounded-xl border p-4">
        <header className="flex flex-wrap items-start justify-between gap-3">
          <div className="grid gap-0.5">
            <h3 className="flex items-center gap-2 text-base font-semibold">
              <BellRing className="size-4 text-primary" />
              Status Pengingat Otomatis
            </h3>
            <p className="text-xs text-muted-foreground">
              Jadwal H-1 dan 2 jam sebelum acara mengikuti zona waktu acara
              {status ? ` (${status.timezone})` : ''}. Perubahan jadwal otomatis memperbarui
              pengingat yang belum terkirim.
            </p>
          </div>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={syncReminders.isPending || remindersQuery.isFetching}
            onClick={handleSync}
          >
            <RefreshCw className={syncReminders.isPending ? 'animate-spin' : ''} />
            Sinkronkan pengingat
          </Button>
        </header>

        {remindersQuery.isPending && <LoadingState label="Memuat status pengingat…" rows={1} />}
        {remindersQuery.isError && (
          <p role="alert" className="text-sm text-destructive">
            Gagal memuat status pengingat: {axiosErrorMessage(remindersQuery.error)}
          </p>
        )}
        {status && (
          <div className="grid gap-3">
            <p className="text-xs text-muted-foreground">
              Peserta aktif (tidak dibatalkan):{' '}
              <span className="font-semibold text-foreground tabular-nums">
                {status.active_attendees}
              </span>
            </p>
            <div className="grid gap-2.5 sm:grid-cols-2">
              {status.reminders.map((item) => (
                <article key={item.kind} className="grid gap-2 rounded-lg border bg-muted/20 p-3">
                  <div className="grid gap-0.5">
                    <h4 className="text-sm font-medium">{item.label}</h4>
                    <p className="text-xs text-muted-foreground">
                      Jadwal: {formatEventZoneTime(item.scheduled_at, status.timezone)} (
                      {status.timezone})
                    </p>
                  </div>
                  <div className="flex flex-wrap gap-1.5 text-xs">
                    <Badge variant="secondary" appearance="light" size="sm">
                      Menunggu: {item.pending}
                    </Badge>
                    <Badge variant="warning" appearance="light" size="sm">
                      Proses: {item.processing}
                    </Badge>
                    <Badge variant="success" appearance="light" size="sm">
                      Terkirim: {item.sent}
                    </Badge>
                    {item.failed > 0 && (
                      <Badge variant="destructive" appearance="light" size="sm">
                        Gagal: {item.failed}
                      </Badge>
                    )}
                  </div>
                </article>
              ))}
            </div>
          </div>
        )}
      </section>

      <form onSubmit={handleAnnouncementSubmit} className="grid gap-3 rounded-xl border p-4">
        <header className="grid gap-0.5">
          <h3 className="flex items-center gap-2 text-base font-semibold">
            <Megaphone className="size-4 text-primary" />
            Pengumuman Perubahan Acara
          </h3>
          <p className="text-xs text-muted-foreground">
            Dikirim melalui antrean email ke{' '}
            <span className="font-semibold text-foreground tabular-nums">{activeCount}</span>{' '}
            peserta aktif/terdaftar (tidak termasuk yang dibatalkan).
          </p>
        </header>

        <div className="grid gap-1.5">
          <label htmlFor="announcement-subject" className="text-sm font-medium">
            Subjek
          </label>
          <Input
            id="announcement-subject"
            value={subject}
            maxLength={160}
            required
            placeholder="Contoh: Perubahan jam mulai kajian"
            onChange={(e) => setSubject(e.target.value)}
          />
        </div>

        <div className="grid gap-1.5">
          <label htmlFor="announcement-message" className="text-sm font-medium">
            Pesan pengumuman
          </label>
          <Textarea
            id="announcement-message"
            value={message}
            maxLength={5000}
            required
            rows={4}
            placeholder="Jelaskan perubahan jadwal, lokasi, atau gerbang agar peserta terdampak mengetahuinya."
            onChange={(e) => setMessage(e.target.value)}
          />
        </div>

        <div className="flex justify-end">
          <Button type="submit" disabled={sendAnnouncement.isPending || activeCount === 0}>
            <Send />
            {sendAnnouncement.isPending ? 'Mengirim…' : 'Kirim pengumuman'}
          </Button>
        </div>
      </form>
    </div>
  )
}
