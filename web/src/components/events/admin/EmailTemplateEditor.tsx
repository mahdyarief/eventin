import { useMutation, useQuery } from '@tanstack/react-query'
import { CheckCircle2, Eye, RotateCcw } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'

import { EmailQueuePanel } from '@/components/events/admin/EmailQueuePanel'
import { EventCommsPanel } from '@/components/events/admin/EventCommsPanel'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EmailTemplateView } from '@/lib/api/models/email'
import { emailQueries } from '@/lib/api/queries/email'

interface EditorBodyProps {
  initial: EmailTemplateView
  scope: 'default' | 'event'
  eventId?: string
  onSaved?: () => void
}

function templateStatusLabel(isCustom: boolean, scope: 'default' | 'event') {
  if (!isCustom) return 'Default'
  return scope === 'event' ? 'Khusus acara' : 'Kustom default'
}

function EmailTemplateEditorBody({ initial, scope, eventId, onSaved }: EditorBodyProps) {
  const [subject, setSubject] = useState(initial.subject)
  const [bodyHTML, setBodyHTML] = useState(initial.body_html)
  const [previewSubj, setPreviewSubj] = useState(initial.preview_subject)
  const [previewHTML, setPreviewHTML] = useState(initial.preview_html)
  const textareaRef = useRef<HTMLTextAreaElement>(null)

  const saveDefault = useMutation(emailQueries.saveDefaultTemplate())
  const saveEvent = useMutation(emailQueries.saveEventTemplate(eventId ?? ''))
  const preview = useMutation(emailQueries.previewTemplate())
  const mutation = scope === 'event' ? saveEvent : saveDefault

  const isDirty = subject !== initial.subject || bodyHTML !== initial.body_html

  function insertPlaceholder(key: string) {
    const token = `{{${key}}}`
    const el = textareaRef.current
    if (!el) {
      setBodyHTML((prev) => `${prev}${token}`)
      return
    }
    const start = el.selectionStart ?? bodyHTML.length
    const end = el.selectionEnd ?? bodyHTML.length
    const next = `${bodyHTML.slice(0, start)}${token}${bodyHTML.slice(end)}`
    setBodyHTML(next)
    requestAnimationFrame(() => {
      el.focus()
      const pos = start + token.length
      el.setSelectionRange(pos, pos)
    })
  }

  function handlePreview() {
    if (preview.isPending) return
    preview.mutate(
      { subject, body_html: bodyHTML },
      {
        onSuccess: (res) => {
          setPreviewSubj(res.subject)
          setPreviewHTML(res.html)
        },
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  function handleSave(e: React.FormEvent) {
    e.preventDefault()
    if (mutation.isPending) return
    mutation.mutate(
      { subject, body_html: bodyHTML },
      {
        onSuccess: (updated) => {
          setSubject(updated.subject)
          setBodyHTML(updated.body_html)
          setPreviewSubj(updated.preview_subject)
          setPreviewHTML(updated.preview_html)
          toast.success('Templat email HTML disimpan')
          onSaved?.()
        },
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  function handleReset() {
    if (mutation.isPending) return
    mutation.mutate(
      { subject: '', body_html: '', reset: true },
      {
        onSuccess: (updated) => {
          setSubject(updated.subject)
          setBodyHTML(updated.body_html)
          setPreviewSubj(updated.preview_subject)
          setPreviewHTML(updated.preview_html)
          toast.success(
            scope === 'event'
              ? 'Acara kembali menggunakan templat email default'
              : 'Templat email default dikembalikan ke bawaan sistem',
          )
        },
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  return (
    <div className="grid min-w-0 items-start gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <form onSubmit={handleSave} className="grid min-w-0 gap-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2 text-sm font-medium">
            <span>Status templat</span>
            <Badge
              variant={initial.is_custom ? 'success' : 'secondary'}
              appearance="light"
              size="sm"
            >
              {templateStatusLabel(initial.is_custom, scope)}
            </Badge>
          </div>
          {initial.is_custom && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              disabled={mutation.isPending}
              onClick={handleReset}
            >
              <RotateCcw />
              Reset ke default
            </Button>
          )}
        </div>

        <label className="grid gap-2 text-sm font-medium">
          Subjek email
          <Input
            value={subject}
            onChange={(e) => setSubject(e.target.value)}
            maxLength={200}
            required
            placeholder="Tiket Anda — {{event}}"
          />
        </label>

        <label className="grid gap-2 text-sm font-medium">
          Isi email (HTML aman)
          <Textarea
            ref={textareaRef}
            value={bodyHTML}
            onChange={(e) => setBodyHTML(e.target.value)}
            rows={11}
            maxLength={20000}
            required
            className="font-mono text-xs leading-relaxed"
            placeholder="<p>Assalamu'alaikum {{name}},</p>"
          />
          <span className="text-right text-xs font-normal text-muted-foreground">
            {bodyHTML.length}/20000 · Tag script/iframe/event handler disanitasi server
          </span>
        </label>

        <div className="grid gap-2">
          <span className="text-xs font-medium text-muted-foreground">
            Sisipkan placeholder (klik untuk menambahkan):
          </span>
          <div className="flex flex-wrap gap-1.5">
            {initial.placeholders.map((p) => (
              <Button
                key={p.key}
                type="button"
                variant="outline"
                size="sm"
                title={p.description}
                onClick={() => insertPlaceholder(p.key)}
                className="h-7 px-2 font-mono text-xs"
              >
                {`{{${p.key}}}`}
              </Button>
            ))}
          </div>
        </div>

        <div className="flex flex-wrap gap-2 border-t pt-4">
          <Button
            type="submit"
            disabled={mutation.isPending || !subject.trim() || !bodyHTML.trim()}
          >
            {mutation.isPending ? 'Menyimpan…' : 'Simpan templat'}
          </Button>
          <Button
            type="button"
            variant="outline"
            disabled={preview.isPending || !subject.trim() || !bodyHTML.trim()}
            onClick={handlePreview}
          >
            <Eye />
            {preview.isPending ? 'Memuat…' : 'Perbarui pratinjau'}
          </Button>
          {isDirty && (
            <Button
              type="button"
              variant="ghost"
              onClick={() => {
                setSubject(initial.subject)
                setBodyHTML(initial.body_html)
                setPreviewSubj(initial.preview_subject)
                setPreviewHTML(initial.preview_html)
              }}
            >
              Batalkan perubahan
            </Button>
          )}
        </div>

        {mutation.isSuccess && (
          <p
            role="status"
            className="flex items-center gap-2 text-sm text-teal-800 dark:text-teal-300"
          >
            <CheckCircle2 className="size-4" />
            Templat email berhasil diperbarui.
          </p>
        )}
        {mutation.isError && (
          <p role="alert" className="text-sm text-destructive">
            {axiosErrorMessage(mutation.error)}
          </p>
        )}
      </form>

      <aside className="grid min-w-0 gap-3 rounded-xl border bg-muted/30 p-4">
        <div className="grid gap-1">
          <h3 className="text-sm font-semibold">Pratinjau email (sandbox)</h3>
          <p className="text-xs text-muted-foreground wrap-anywhere">
            Subjek: <span className="font-medium text-foreground">{previewSubj}</span>
          </p>
        </div>
        <iframe
          title="Pratinjau email HTML"
          sandbox=""
          srcDoc={previewHTML}
          className="h-[420px] w-full rounded-lg border bg-white"
        />
      </aside>
    </div>
  )
}

export function DefaultEmailTemplateEditor() {
  const query = useQuery(emailQueries.defaultTemplate())
  if (query.isPending) return <p className="text-sm text-muted-foreground">Memuat templat…</p>
  if (query.isError)
    return (
      <p role="alert" className="text-sm text-destructive">
        Gagal memuat templat email: {axiosErrorMessage(query.error)}
      </p>
    )
  return (
    <EmailTemplateEditorBody
      key={query.data.updated_at ?? 'default'}
      initial={query.data}
      scope="default"
    />
  )
}

export function EventEmailTemplateEditor({
  eventId,
  onSaved,
}: {
  eventId: string
  onSaved?: () => void
}) {
  const query = useQuery(emailQueries.eventTemplate(eventId))
  if (query.isPending) {
    return (
      <p role="status" className="px-5 pb-6 text-sm text-muted-foreground">
        Memuat templat email…
      </p>
    )
  }
  if (query.isError) {
    return (
      <p role="alert" className="px-5 pb-6 text-sm text-destructive">
        Gagal memuat templat email: {axiosErrorMessage(query.error)}
      </p>
    )
  }
  return (
    <div className="grid gap-8 px-5 pb-6">
      <EventCommsPanel eventId={eventId} />
      <EmailTemplateEditorBody
        key={`${eventId}-${query.data.is_custom}-${query.data.updated_at ?? 'def'}`}
        initial={query.data}
        scope="event"
        eventId={eventId}
        onSaved={onSaved}
      />
      <section className="grid gap-3 border-t pt-6">
        <header>
          <h3 className="text-base font-semibold">Antrean Email Acara</h3>
          <p className="text-xs text-muted-foreground">
            Coba ulang pengiriman yang gagal tanpa menerbitkan tiket baru.
          </p>
        </header>
        <EmailQueuePanel eventId={eventId} />
      </section>
    </div>
  )
}
