import { useMutation, useQuery } from '@tanstack/react-query'
import { CheckCircle2, RotateCcw } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { WhatsAppTemplateView } from '@/lib/api/models/whatsapp'
import { whatsappTemplateQueries } from '@/lib/api/queries/whatsapp'
import {
  buildSampleWhatsAppData,
  buildWhatsAppShareUrl,
  renderWhatsAppTemplate,
  WHATSAPP_PLACEHOLDERS,
} from '@/lib/whatsapp'

interface EditorBodyProps {
  initial: WhatsAppTemplateView
  scope: 'default' | 'event'
  eventId?: string
  onSaved?: () => void
}

function templateStatusLabel(isCustom: boolean, scope: 'default' | 'event') {
  if (!isCustom) return 'Default'
  return scope === 'event' ? 'Khusus acara' : 'Kustom default'
}

function WhatsAppTemplateEditorBody({ initial, scope, eventId, onSaved }: EditorBodyProps) {
  const [body, setBody] = useState(initial.body)
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const saveDefault = useMutation(whatsappTemplateQueries.saveDefault())
  const saveEvent = useMutation(whatsappTemplateQueries.saveEvent(eventId ?? ''))
  const mutation = scope === 'event' ? saveEvent : saveDefault

  const placeholders =
    initial.placeholders.length > 0 ? initial.placeholders : WHATSAPP_PLACEHOLDERS
  const preview = renderWhatsAppTemplate(body, buildSampleWhatsAppData(placeholders))
  const previewUrl = buildWhatsAppShareUrl('081234567890', preview)
  const isDirty = body !== initial.body

  function insertPlaceholder(key: string) {
    const token = `{{${key}}}`
    const el = textareaRef.current
    if (!el) {
      setBody((prev) => `${prev}${token}`)
      return
    }
    const start = el.selectionStart ?? body.length
    const end = el.selectionEnd ?? body.length
    const next = `${body.slice(0, start)}${token}${body.slice(end)}`
    setBody(next)
    requestAnimationFrame(() => {
      el.focus()
      const pos = start + token.length
      el.setSelectionRange(pos, pos)
    })
  }

  function handleSave(e: React.FormEvent) {
    e.preventDefault()
    if (mutation.isPending) return
    mutation.mutate(
      { body },
      {
        onSuccess: (updated) => {
          setBody(updated.body)
          toast.success('Templat pesan WhatsApp disimpan')
          onSaved?.()
        },
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  function handleReset() {
    if (mutation.isPending) return
    mutation.mutate(
      { body: '', reset: true },
      {
        onSuccess: (updated) => {
          setBody(updated.body)
          toast.success(
            scope === 'event'
              ? 'Acara kembali menggunakan templat default'
              : 'Templat default dikembalikan ke bawaan sistem',
          )
        },
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  return (
    <div className="grid min-w-0 items-start gap-5 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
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
          Pesan WhatsApp
          <Textarea
            ref={textareaRef}
            value={body}
            onChange={(e) => setBody(e.target.value)}
            rows={10}
            maxLength={2000}
            required
            placeholder="Tulis templat pesan dengan placeholder seperti {{name}}, {{event}}, {{code}}…"
          />
          <span className="text-right text-xs font-normal text-muted-foreground">
            {body.length}/2000
          </span>
        </label>

        <div className="grid gap-2">
          <span className="text-xs font-medium text-muted-foreground">
            Sisipkan placeholder (klik untuk menambahkan):
          </span>
          <div className="flex flex-wrap gap-1.5">
            {placeholders.map((p) => (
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
          <Button type="submit" disabled={mutation.isPending || !body.trim()}>
            {mutation.isPending ? 'Menyimpan…' : 'Simpan templat'}
          </Button>
          {isDirty && (
            <Button type="button" variant="outline" onClick={() => setBody(initial.body)}>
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
            Templat berhasil diperbarui.
          </p>
        )}
        {mutation.isError && (
          <p role="alert" className="text-sm text-destructive">
            {axiosErrorMessage(mutation.error)}
          </p>
        )}
      </form>

      <aside className="grid min-w-0 gap-3 rounded-xl border bg-muted/30 p-4">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-sm font-semibold">Pratinjau pesan</h3>
          <span className="text-xs text-muted-foreground">0812… → 62812…</span>
        </div>
        <div className="rounded-lg border bg-background p-3 text-sm leading-relaxed whitespace-pre-wrap wrap-anywhere">
          {preview || <span className="text-muted-foreground">Pratinjau akan muncul di sini.</span>}
        </div>
        <a
          href={previewUrl}
          target="_blank"
          rel="noopener noreferrer"
          className="text-xs font-medium text-teal-800 underline underline-offset-4 hover:opacity-80 dark:text-teal-300"
        >
          Uji buka tautan wa.me
        </a>
      </aside>
    </div>
  )
}

export function DefaultWhatsAppTemplateEditor() {
  const query = useQuery(whatsappTemplateQueries.default())
  if (query.isPending) return <p className="text-sm text-muted-foreground">Memuat templat…</p>
  if (query.isError)
    return (
      <p role="alert" className="text-sm text-destructive">
        Gagal memuat templat WhatsApp: {axiosErrorMessage(query.error)}
      </p>
    )
  return (
    <WhatsAppTemplateEditorBody
      key={query.data.updated_at ?? 'default'}
      initial={query.data}
      scope="default"
    />
  )
}

export function EventWhatsAppTemplateEditor({
  eventId,
  onSaved,
}: {
  eventId: string
  onSaved?: () => void
}) {
  const query = useQuery(whatsappTemplateQueries.event(eventId))
  if (query.isPending) {
    return (
      <p role="status" className="px-5 pb-6 text-sm text-muted-foreground">
        Memuat templat WhatsApp…
      </p>
    )
  }
  if (query.isError) {
    return (
      <p role="alert" className="px-5 pb-6 text-sm text-destructive">
        Gagal memuat templat WhatsApp: {axiosErrorMessage(query.error)}
      </p>
    )
  }
  return (
    <div className="px-5 pb-6">
      <WhatsAppTemplateEditorBody
        key={`${eventId}-${query.data.is_custom}-${query.data.updated_at ?? 'def'}`}
        initial={query.data}
        scope="event"
        eventId={eventId}
        onSaved={onSaved}
      />
    </div>
  )
}
