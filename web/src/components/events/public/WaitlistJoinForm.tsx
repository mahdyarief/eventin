import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'

import { Input } from '@/components/ui/input'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'
import { collectVisibleAnswers, type FormAnswers } from '@/lib/form-rules'

import { DynamicFormFields } from './DynamicFormFields'
import { PublicAction } from './public-action'
import { SessionAreaSelector } from './SessionAreaSelector'
import { WhatsAppField } from './WhatsAppField'

interface WaitlistJoinFormProps {
  event: PublicEvent
  defaultName?: string
  defaultEmail?: string
  accentColor: string
}

export function WaitlistJoinForm({
  event,
  defaultName = '',
  defaultEmail = '',
  accentColor,
}: WaitlistJoinFormProps) {
  const [sessionId, setSessionId] = useState('')
  const [area, setArea] = useState<'' | 'ikhwan' | 'akhwat'>('')
  const [answers, setAnswers] = useState<FormAnswers>({})
  const formFields = event.form_fields ?? []
  const join = useMutation(publicEventQueries.joinWaitlist(event.slug))

  const form = useTextForm({ name: defaultName, email: defaultEmail, phone: '' }, (values) => {
    if (join.isPending) return
    join.mutate({
      name: values.name.trim(),
      email: values.email.trim(),
      phone: values.phone.trim(),
      session_id: sessionId || null,
      area: event.enable_area_quota ? area : '',
      answers: collectVisibleAnswers(formFields, answers),
    })
  })

  if (join.data) {
    const entry = join.data
    return (
      <div role="status" className="space-y-3 rounded-xl bg-accent p-4 text-sm text-foreground">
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
    <form onSubmit={form.onSubmit} className="space-y-4" data-signup-form="">
      <p className="text-sm text-muted-foreground">
        Kuota saat ini penuh. Masuk daftar tunggu otomatis — kami akan menawarkan tempat kosong
        sesuai urutan antrean dengan batas waktu klaim {event.waitlist_offer_hours ?? 24} jam.
      </p>
      <label className="block text-sm font-bold">
        Nama lengkap
        <Input
          variant="xl"
          className="mt-1.5 bg-card font-normal"
          {...form.field('name')}
          autoComplete="name"
          required
          maxLength={150}
          pattern=".*\S.*"
        />
      </label>
      <label className="block text-sm font-bold">
        Email
        <Input
          variant="xl"
          className="mt-1.5 bg-card font-normal"
          type="email"
          {...form.field('email')}
          autoComplete="email"
          required
          maxLength={254}
        />
      </label>
      <WhatsAppField required={Boolean(event.require_phone)} inputProps={form.field('phone')} />
      <SessionAreaSelector
        event={event}
        sessionId={sessionId}
        area={area}
        onSessionChange={setSessionId}
        onAreaChange={setArea}
        allowFull
      />
      <DynamicFormFields
        fields={formFields}
        answers={answers}
        onChange={(key, value) => setAnswers((prev) => ({ ...prev, [key]: value }))}
      />
      {join.error && (
        <p role="alert" className="rounded-lg bg-destructive-soft p-3 text-sm text-destructive">
          {axiosErrorMessage(join.error)}
        </p>
      )}
      <PublicAction
        type="submit"
        style={{ backgroundColor: accentColor }}
        disabled={join.isPending}
      >
        {join.isPending ? 'Memproses…' : 'Masuk daftar tunggu'}
      </PublicAction>
    </form>
  )
}
