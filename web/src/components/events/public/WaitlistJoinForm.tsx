import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'

import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'

import { SessionAreaSelector } from './SessionAreaSelector'

interface WaitlistJoinFormProps {
  event: PublicEvent
  defaultName?: string
  defaultEmail?: string
  primaryClassName: string
  inputClassName: string
  accentColor: string
}

export function WaitlistJoinForm({
  event,
  defaultName = '',
  defaultEmail = '',
  primaryClassName,
  inputClassName,
  accentColor,
}: WaitlistJoinFormProps) {
  const [sessionId, setSessionId] = useState('')
  const [area, setArea] = useState<'' | 'ikhwan' | 'akhwat'>('')
  const join = useMutation(publicEventQueries.joinWaitlist(event.slug))

  const form = useTextForm({ name: defaultName, email: defaultEmail, phone: '' }, (values) => {
    if (join.isPending) return
    join.mutate({
      name: values.name.trim(),
      email: values.email.trim(),
      phone: values.phone.trim(),
      session_id: sessionId || null,
      area: event.enable_area_quota ? area : '',
    })
  })

  if (join.data) {
    const entry = join.data
    return (
      <div role="status" className="space-y-3 rounded-xl bg-[#eef7f4] p-4 text-sm text-[#184d41]">
        <p className="font-bold">Anda sudah masuk daftar tunggu!</p>
        <p>
          Posisi antrean Anda saat ini: <strong>#{entry.position ?? '-'}</strong>. Jika ada peserta
          yang membatalkan tiket, tautan klaim akan dikirim ke <strong>{entry.email}</strong> dengan
          batas waktu klaim {event.waitlist_offer_hours ?? 24} jam.
        </p>
      </div>
    )
  }

  return (
    <form onSubmit={form.onSubmit} className="space-y-4">
      <p className="text-sm text-[#506860]">
        Kuota saat ini penuh. Masuk daftar tunggu otomatis — kami akan menawarkan tempat kosong
        sesuai urutan antrean dengan batas waktu klaim {event.waitlist_offer_hours ?? 24} jam.
      </p>
      <label className="block text-sm font-bold">
        Nama lengkap
        <input
          className={inputClassName}
          {...form.field('name')}
          autoComplete="name"
          required
          maxLength={150}
          pattern=".*\S.*"
        />
      </label>
      <label className="block text-sm font-bold">
        Email
        <input
          className={inputClassName}
          type="email"
          {...form.field('email')}
          autoComplete="email"
          required
          maxLength={254}
        />
      </label>
      <label className="block text-sm font-bold">
        Nomor WhatsApp <span className="font-normal text-[#526c66]">(opsional)</span>
        <input
          className={inputClassName}
          type="tel"
          {...form.field('phone')}
          autoComplete="tel"
          maxLength={32}
        />
      </label>
      <SessionAreaSelector
        event={event}
        sessionId={sessionId}
        area={area}
        inputClassName={inputClassName}
        onSessionChange={setSessionId}
        onAreaChange={setArea}
      />
      {join.error && (
        <p role="alert" className="rounded-lg bg-[#fff0ea] p-3 text-sm text-[#982e10]">
          {axiosErrorMessage(join.error)}
        </p>
      )}
      <button
        type="submit"
        className={primaryClassName}
        style={{ backgroundColor: accentColor }}
        disabled={join.isPending}
      >
        {join.isPending ? 'Memproses…' : 'Masuk daftar tunggu'}
      </button>
    </form>
  )
}
