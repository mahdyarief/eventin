import { IconLock } from '@tabler/icons-react'

export function TicketHolderInfoBox({ info }: { info?: string }) {
  const trimmed = info?.trim()
  if (!trimmed) return null
  return (
    <div className="rounded-xl border border-border bg-muted/50 p-4 text-left text-sm text-foreground">
      <p className="flex items-center gap-1.5 font-bold">
        <IconLock size={15} aria-hidden />
        <span>Informasi pemegang tiket</span>
      </p>
      <p className="mt-1.5 whitespace-pre-line wrap-anywhere text-foreground">{trimmed}</p>
    </div>
  )
}
