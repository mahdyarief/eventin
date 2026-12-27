import { IconLock } from '@tabler/icons-react'

export function TicketHolderInfoBox({ info }: { info?: string }) {
  const trimmed = info?.trim()
  if (!trimmed) return null
  return (
    <div className="rounded-xl border border-[#dbe5df] bg-[#f4f8f6] p-4 text-left text-sm text-[#163a35]">
      <p className="flex items-center gap-1.5 font-bold">
        <IconLock size={15} aria-hidden />
        <span>Informasi pemegang tiket</span>
      </p>
      <p className="mt-1.5 whitespace-pre-line wrap-anywhere text-[#215247]">{trimmed}</p>
    </div>
  )
}
