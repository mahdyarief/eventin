import { useMutation } from '@tanstack/react-query'
import { Check, Lock } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { publicEventQueries } from '@/lib/api/queries/public-events'

interface InviteCodeFieldProps {
  slug: string
  required: boolean
  code: string
  token: string
  onCodeChange: (value: string) => void
}

export function InviteCodeField({
  slug,
  required,
  code,
  token,
  onCodeChange,
}: InviteCodeFieldProps) {
  const preview = useMutation(publicEventQueries.previewInvite(slug))

  if (token) {
    return (
      <div className="flex items-center gap-2 rounded-xl border border-primary/30 bg-accent px-3.5 py-2.5 text-sm text-primary">
        <Check size={18} aria-hidden />
        <span>Tautan undangan terdeteksi dan siap digunakan saat mendaftar.</span>
      </div>
    )
  }

  return (
    <div className="space-y-1.5">
      <label className="block text-sm font-bold">
        <span className="inline-flex items-center gap-1.5">
          <Lock size={15} aria-hidden />
          Kode undangan{' '}
          {!required && <span className="font-normal text-muted-foreground">(opsional)</span>}
        </span>
        <div className="mt-1.5 flex gap-2">
          <Input
            variant="xl"
            className="bg-card font-mono font-normal uppercase"
            value={code}
            required={required}
            maxLength={32}
            placeholder="Mis. INV-ABCD1234"
            onChange={(e) => {
              onCodeChange(e.target.value.toUpperCase())
              preview.reset()
            }}
          />
          <Button
            type="button"
            disabled={!code.trim() || preview.isPending}
            onClick={() => preview.mutate({ code: code.trim() })}
            variant="outline"
            className="h-auto shrink-0 rounded-xl px-3.5 font-bold text-primary"
          >
            {preview.isPending ? 'Cek…' : 'Cek'}
          </Button>
        </div>
      </label>
      {preview.data && (
        <p className="text-xs font-medium text-primary">
          Undangan valid{preview.data.label ? ` (${preview.data.label})` : ''} · Sisa kuota:{' '}
          {preview.data.remaining_uses}
        </p>
      )}
      {preview.error && (
        <p role="alert" className="text-xs font-medium text-destructive">
          {axiosErrorMessage(preview.error)}
        </p>
      )}
    </div>
  )
}
