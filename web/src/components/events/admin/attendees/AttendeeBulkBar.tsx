import { Ban, Mail, X } from 'lucide-react'

import { Button } from '@/components/ui/button'

interface AttendeeBulkBarProps {
  count: number
  pending: boolean
  onResend: () => void
  onRevoke: () => void
  onClear: () => void
}

export function AttendeeBulkBar({
  count,
  pending,
  onResend,
  onRevoke,
  onClear,
}: AttendeeBulkBarProps) {
  if (count === 0) return null

  return (
    <div
      role="region"
      aria-label="Tindakan massal peserta"
      className="flex flex-wrap items-center gap-2 rounded-xl border bg-muted/40 px-4 py-2.5 text-sm"
    >
      <span className="mr-auto font-medium tabular-nums">{count} peserta dipilih</span>
      <Button variant="outline" size="sm" disabled={pending} onClick={onResend}>
        <Mail />
        Kirim ulang terpilih
      </Button>
      <Button
        variant="outline"
        size="sm"
        className="text-destructive hover:text-destructive"
        disabled={pending}
        onClick={onRevoke}
      >
        <Ban />
        Cabut terpilih
      </Button>
      <Button
        variant="ghost"
        size="sm"
        disabled={pending}
        aria-label="Batalkan pilihan"
        onClick={onClear}
      >
        <X />
        Batal pilih
      </Button>
    </div>
  )
}
