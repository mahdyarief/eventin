import {
  Bold,
  Heading3,
  Italic,
  Link2,
  List,
  ListOrdered,
  Quote,
  RemoveFormatting,
  Underline,
} from 'lucide-react'
import { useEffect, useRef, useState, type ClipboardEvent } from 'react'

import { Button } from '@/components/ui/button'
import { sanitizeRichHtml } from '@/lib/safe-html'

import { RichTextLinkDialog } from './RichTextLinkDialog'

interface RichTextEditorProps {
  value: string
  onChange: (html: string) => void
  maxLength?: number
}

const toolbarActions = [
  { label: 'Tebal', cmd: 'bold', Icon: Bold },
  { label: 'Miring', cmd: 'italic', Icon: Italic },
  { label: 'Garis bawah', cmd: 'underline', Icon: Underline },
  { label: 'Subjudul', cmd: 'formatBlock', arg: 'H3', Icon: Heading3 },
  { label: 'Daftar poin', cmd: 'insertUnorderedList', Icon: List },
  { label: 'Daftar bernomor', cmd: 'insertOrderedList', Icon: ListOrdered },
  { label: 'Kutipan', cmd: 'formatBlock', arg: 'BLOCKQUOTE', Icon: Quote },
  { label: 'Hapus format', cmd: 'removeFormat', Icon: RemoveFormatting },
] as const

export function RichTextEditor({ value, onChange, maxLength = 20000 }: RichTextEditorProps) {
  const editorRef = useRef<HTMLDivElement>(null)
  const linkRangeRef = useRef<Range | null>(null)
  const pendingLinkRef = useRef('')
  const [linkOpen, setLinkOpen] = useState(false)

  useEffect(() => {
    const el = editorRef.current
    if (!el || el.innerHTML === value) return
    el.innerHTML = sanitizeRichHtml(value)
  }, [value])

  function emitChange() {
    const el = editorRef.current
    if (!el) return
    onChange(el.innerHTML)
  }

  function applyCommand(cmd: string, arg?: string) {
    editorRef.current?.focus()
    document.execCommand(cmd, false, arg)
    emitChange()
  }

  function openLinkDialog() {
    const selection = window.getSelection()
    const inEditor = editorRef.current?.contains(selection?.anchorNode ?? null)
    linkRangeRef.current = inEditor && selection?.rangeCount ? selection.getRangeAt(0) : null
    setLinkOpen(true)
  }

  function restoreSelection() {
    editorRef.current?.focus()
    const range = linkRangeRef.current
    if (range) {
      const selection = window.getSelection()
      selection?.removeAllRanges()
      selection?.addRange(range)
    }
    const url = pendingLinkRef.current
    pendingLinkRef.current = ''
    if (url) applyCommand('createLink', url)
  }

  function handlePaste(event: ClipboardEvent<HTMLDivElement>) {
    event.preventDefault()
    const plain = event.clipboardData.getData('text/plain')
    document.execCommand('insertText', false, plain)
    emitChange()
  }

  const overLimit = value.length > maxLength

  return (
    <div className="grid gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <span className="text-sm font-medium">Deskripsi acara (opsional)</span>
        <span className={overLimit ? 'text-xs text-destructive' : 'text-xs text-muted-foreground'}>
          {value.length.toLocaleString('id-ID')} / {maxLength.toLocaleString('id-ID')}
        </span>
      </div>
      <div className="overflow-hidden rounded-md border border-input bg-background focus-within:ring-2 focus-within:ring-ring/30">
        <div
          role="toolbar"
          aria-label="Alat format deskripsi"
          className="flex flex-wrap items-center gap-0.5 border-b bg-muted/40 p-1.5"
        >
          {toolbarActions.map(({ label, cmd, Icon, ...rest }) => (
            <Button
              key={label}
              type="button"
              variant="ghost"
              size="icon"
              className="size-8"
              title={label}
              aria-label={label}
              onClick={() => applyCommand(cmd, 'arg' in rest ? rest.arg : undefined)}
            >
              <Icon className="size-4" />
            </Button>
          ))}
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="size-8"
            title="Tambah tautan"
            aria-label="Tambah tautan"
            onClick={openLinkDialog}
          >
            <Link2 className="size-4" />
          </Button>
        </div>
        <div
          ref={editorRef}
          contentEditable
          suppressContentEditableWarning
          role="textbox"
          aria-multiline="true"
          aria-label="Deskripsi acara"
          onInput={emitChange}
          onBlur={emitChange}
          onPaste={handlePaste}
          className="min-h-36 max-h-80 overflow-y-auto px-3 py-2.5 text-sm leading-relaxed outline-none [&_a]:text-primary [&_a]:underline [&_blockquote]:my-2 [&_blockquote]:border-l-2 [&_blockquote]:border-muted-foreground/40 [&_blockquote]:pl-3 [&_blockquote]:text-muted-foreground [&_h2]:mt-3 [&_h2]:text-base [&_h2]:font-semibold [&_h3]:mt-3 [&_h3]:text-sm [&_h3]:font-semibold [&_ol]:my-2 [&_ol]:list-decimal [&_ol]:pl-5 [&_p]:my-1.5 [&_ul]:my-2 [&_ul]:list-disc [&_ul]:pl-5"
        />
      </div>
      <p className="text-xs text-muted-foreground">
        Format teks dibersihkan otomatis di server agar aman ditampilkan di halaman publik.
      </p>
      <RichTextLinkDialog
        open={linkOpen}
        onOpenChange={setLinkOpen}
        onSubmit={(url) => {
          pendingLinkRef.current = url
        }}
        onClosed={restoreSelection}
      />
    </div>
  )
}
