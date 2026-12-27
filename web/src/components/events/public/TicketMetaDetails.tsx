import { IconDoorEnter, IconLayersSubtract, IconUsers } from '@tabler/icons-react'

function formatArea(area?: string): string {
  if (area === 'ikhwan') return 'Ikhwan'
  if (area === 'akhwat') return 'Akhwat'
  return ''
}

export function TicketMetaDetails({
  sessionTitle,
  area,
  gate,
}: {
  sessionTitle?: string
  area?: string
  gate?: string
}) {
  const areaLabel = formatArea(area)
  if (!sessionTitle && !areaLabel && !gate) return null

  return (
    <dl className="mx-auto grid max-w-sm gap-1.5 rounded-xl border border-[#dbe5df] bg-[#f6faf8] px-3.5 py-2.5 text-left text-xs text-[#215247]">
      {sessionTitle && (
        <div className="flex items-center gap-2">
          <IconLayersSubtract size={15} className="shrink-0 text-[#086451]" aria-hidden />
          <dt className="text-[#526c66]">Sesi:</dt>
          <dd className="font-bold wrap-anywhere">{sessionTitle}</dd>
        </div>
      )}
      {areaLabel && (
        <div className="flex items-center gap-2">
          <IconUsers size={15} className="shrink-0 text-[#086451]" aria-hidden />
          <dt className="text-[#526c66]">Area:</dt>
          <dd className="font-bold">{areaLabel}</dd>
        </div>
      )}
      {gate && (
        <div className="flex items-center gap-2">
          <IconDoorEnter size={15} className="shrink-0 text-[#086451]" aria-hidden />
          <dt className="text-[#526c66]">Gerbang:</dt>
          <dd className="font-bold wrap-anywhere">{gate}</dd>
        </div>
      )}
    </dl>
  )
}
