import { useMutation, useQuery } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { EventFormField } from '@/lib/api/models/event-form'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

import {
  draftToFormPayload,
  emptyDraftFormField,
  fromServerFormField,
  type DraftFormField,
} from './event-form-draft'
import { EventFormFieldCard } from './EventFormFieldCard'

export function EventFormBuilder({ event, onDone }: { event: ManagedEvent; onDone: () => void }) {
  const fieldsQuery = useQuery(adminEventQueries.formFields(event.id))

  if (fieldsQuery.isPending) {
    return (
      <p role="status" className="px-5 py-6 text-sm text-muted-foreground">
        Memuat formulir pendaftaran…
      </p>
    )
  }

  if (fieldsQuery.error) {
    return (
      <div className="space-y-3 px-5 py-6">
        <p
          role="alert"
          className="rounded-lg border border-destructive p-3 text-sm text-destructive"
        >
          {axiosErrorMessage(fieldsQuery.error)}
        </p>
        <Button variant="outline" onClick={() => void fieldsQuery.refetch()}>
          Coba lagi
        </Button>
      </div>
    )
  }

  return (
    <FormBuilderBody
      key={fieldsQuery.dataUpdatedAt}
      eventId={event.id}
      initial={fieldsQuery.data ?? []}
      onDone={onDone}
    />
  )
}

function FormBuilderBody({
  eventId,
  initial,
  onDone,
}: {
  eventId: string
  initial: EventFormField[]
  onDone: () => void
}) {
  const [items, setItems] = useState<DraftFormField[]>(() => initial.map(fromServerFormField))
  const [error, setError] = useState('')
  const save = useMutation(adminEventQueries.replaceFormFields(eventId))

  function updateItem(key: string, patch: Partial<DraftFormField>) {
    setItems((current) => current.map((item) => (item.key === key ? { ...item, ...patch } : item)))
  }

  function moveItem(index: number, delta: -1 | 1) {
    setItems((current) => {
      const target = index + delta
      if (target < 0 || target >= current.length) return current
      const next = [...current]
      const [moved] = next.splice(index, 1)
      next.splice(target, 0, moved)
      return next
    })
  }

  function removeItem(key: string) {
    setItems((current) => current.filter((item) => item.key !== key))
  }

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError('')
    const fields = items.map((item, index) => draftToFormPayload(item, index))
    save.mutate(
      { id: eventId, fields },
      {
        onSuccess: () => {
          toast.success('Formulir pendaftaran disimpan.')
          onDone()
        },
        onError: (err) => setError(axiosErrorMessage(err)),
      },
    )
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4 px-5 py-5">
      <p className="text-sm text-muted-foreground">
        Nama lengkap, email, dan nomor WhatsApp sudah otomatis tersedia. Tambahkan pertanyaan
        tambahan beserta kondisi kemunculan dan aturan kelayakan bila diperlukan.
      </p>

      {error && (
        <p
          role="alert"
          className="rounded-lg border border-destructive p-3 text-sm text-destructive"
        >
          {error}
        </p>
      )}

      {items.length === 0 && (
        <p className="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground">
          Belum ada pertanyaan tambahan.
        </p>
      )}

      <div className="space-y-3">
        {items.map((item, index) => (
          <EventFormFieldCard
            key={item.key}
            item={item}
            index={index}
            total={items.length}
            otherKeys={items
              .filter((other) => other.key !== item.key && other.field_key.trim() !== '')
              .map((other) => ({ field_key: other.field_key.trim(), label: other.label.trim() }))}
            onChange={(patch) => updateItem(item.key, patch)}
            onMove={(delta) => moveItem(index, delta)}
            onRemove={() => removeItem(item.key)}
          />
        ))}
      </div>

      <Button
        type="button"
        variant="outline"
        className="w-full"
        onClick={() => setItems((current) => [...current, emptyDraftFormField()])}
      >
        <Plus />
        Tambah pertanyaan
      </Button>

      <div className="flex justify-end gap-2 border-t pt-4">
        <Button type="button" variant="outline" onClick={onDone}>
          Batal
        </Button>
        <Button type="submit" disabled={save.isPending}>
          {save.isPending ? 'Menyimpan…' : 'Simpan formulir'}
        </Button>
      </div>
    </form>
  )
}
