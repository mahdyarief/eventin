import { AlertTriangle, Check, Copy } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import type { APIKeyCreated } from '@/lib/api/models/api-key'

function CopyValueRow({
  id,
  label,
  value,
  copyAriaLabel,
  successMessage,
}: {
  id: string
  label: string
  value: string
  copyAriaLabel: string
  successMessage: string
}) {
  const [copied, setCopied] = useState(false)

  async function handleCopy() {
    try {
      await navigator.clipboard.writeText(value)
      setCopied(true)
      toast.success(successMessage)
      window.setTimeout(() => setCopied(false), 2000)
    } catch {
      toast.error('Gagal menyalin ke papan klip. Salin teks secara manual.')
    }
  }

  return (
    <div className="grid gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      <div className="flex items-start gap-2">
        <code
          id={id}
          className="min-w-0 flex-1 rounded-md border bg-muted px-3 py-2 font-mono text-xs leading-relaxed break-all select-all"
        >
          {value}
        </code>
        <Button
          type="button"
          variant="outline"
          size="md"
          className="shrink-0"
          aria-label={copyAriaLabel}
          onClick={() => void handleCopy()}
        >
          {copied ? <Check /> : <Copy />}
          {copied ? 'Tersalin' : 'Salin'}
        </Button>
      </div>
    </div>
  )
}

export function APIKeyCreatedDialog({
  created,
  onClose,
  onCloseAutoFocus,
}: {
  created: APIKeyCreated | null
  onClose: () => void
  onCloseAutoFocus?: (event: Event) => void
}) {
  const mcpUrl = `${window.location.origin}/mcp`

  return (
    <Dialog open={created !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent onCloseAutoFocus={onCloseAutoFocus}>
        <DialogHeader>
          <DialogTitle>Kunci API dibuat</DialogTitle>
          <DialogDescription>
            {created ? `Simpan kunci "${created.name}" di tempat yang aman.` : ''}
          </DialogDescription>
        </DialogHeader>
        {created && (
          <div className="grid gap-4">
            <div
              role="note"
              className="flex items-start gap-2.5 rounded-lg border border-warning/40 bg-warning-soft p-3 text-sm text-warning"
            >
              <AlertTriangle className="mt-0.5 size-4 shrink-0" />
              <p>Kunci ini tidak akan ditampilkan lagi.</p>
            </div>
            <CopyValueRow
              id="created-api-key-value"
              label="Kunci API"
              value={created.key}
              copyAriaLabel="Salin kunci API"
              successMessage="Kunci API disalin."
            />
            <CopyValueRow
              id="created-api-key-mcp-url"
              label="Alamat MCP"
              value={mcpUrl}
              copyAriaLabel="Salin alamat MCP"
              successMessage="Alamat MCP disalin."
            />
          </div>
        )}
        <DialogFooter>
          <Button type="button" onClick={onClose}>
            Selesai
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
