import type { EventSession } from '@/lib/api/models/admin-event'
import type { PublicEvent } from '@/lib/api/queries/public-events'

interface SessionAreaSelectorProps {
  event: PublicEvent
  sessionId: string
  area: '' | 'ikhwan' | 'akhwat'
  inputClassName: string
  onSessionChange: (sessionId: string) => void
  onAreaChange: (area: '' | 'ikhwan' | 'akhwat') => void
}

function sessionQuotaLabel(session: EventSession): string {
  if (session.capacity == null) return ''
  const remaining = Math.max(session.capacity - (session.registered ?? 0), 0)
  return remaining <= 0 ? ' (Penuh)' : ` (Sisa ${remaining.toLocaleString('id-ID')})`
}

function areaQuotaInfo(
  capacity: number | null | undefined,
  registered: number | undefined,
): { remaining: number | null; full: boolean } {
  if (capacity == null) return { remaining: null, full: false }
  const remaining = Math.max(capacity - (registered ?? 0), 0)
  return { remaining, full: remaining <= 0 }
}

function areaQuotaText(info: { remaining: number | null; full: boolean }): string {
  if (info.remaining === null) return 'Mengikuti kuota acara'
  if (info.full) return 'Kuota penuh'
  return `${info.remaining.toLocaleString('id-ID')} tempat tersisa`
}

export function SessionAreaSelector({
  event,
  sessionId,
  area,
  inputClassName,
  onSessionChange,
  onAreaChange,
}: SessionAreaSelectorProps) {
  const sessions = event.sessions ?? []
  const hasSessionQuotaOrChoice = sessions.length > 0
  const showArea = Boolean(event.enable_area_quota)

  if (!hasSessionQuotaOrChoice && !showArea) return null

  const ikhwan = areaQuotaInfo(event.ikhwan_capacity, event.ikhwan_registered)
  const akhwat = areaQuotaInfo(event.akhwat_capacity, event.akhwat_registered)

  return (
    <div className="space-y-4">
      {hasSessionQuotaOrChoice && (
        <label className="block text-sm font-bold">
          Pilihan sesi <span className="font-normal text-[#526c66]">(opsional)</span>
          <select
            className={inputClassName}
            value={sessionId}
            onChange={(e) => onSessionChange(e.target.value)}
          >
            <option value="">Seluruh sesi acara</option>
            {sessions.map((session) => {
              const full =
                session.capacity != null && session.capacity - (session.registered ?? 0) <= 0
              return (
                <option key={session.id} value={session.id} disabled={full}>
                  {session.title}
                  {session.gate ? ` · ${session.gate}` : ''}
                  {sessionQuotaLabel(session)}
                </option>
              )
            })}
          </select>
        </label>
      )}

      {showArea && (
        <fieldset className="space-y-2">
          <legend className="text-sm font-bold">
            Area peserta <span className="text-[#982e10]">*</span>
          </legend>
          <div className="grid gap-2 sm:grid-cols-2">
            {(
              [
                {
                  value: 'ikhwan' as const,
                  label: 'Ikhwan',
                  gate: event.ikhwan_gate,
                  info: ikhwan,
                },
                {
                  value: 'akhwat' as const,
                  label: 'Akhwat',
                  gate: event.akhwat_gate,
                  info: akhwat,
                },
              ] as const
            ).map((opt) => {
              const selected = area === opt.value
              return (
                <label
                  key={opt.value}
                  className={`flex cursor-pointer flex-col gap-0.5 rounded-xl border px-3.5 py-2.5 text-sm transition ${
                    selected
                      ? 'border-[#086451] bg-[#edf6f3] text-[#083c33]'
                      : 'border-[#c8d6d1] bg-white text-[#215247]'
                  } ${opt.info.full ? 'cursor-not-allowed opacity-55' : ''}`}
                >
                  <span className="flex items-center gap-2 font-bold">
                    <input
                      type="radio"
                      name="registration-area"
                      value={opt.value}
                      required
                      disabled={opt.info.full}
                      checked={selected}
                      onChange={() => onAreaChange(opt.value)}
                      className="accent-[#086451]"
                    />
                    {opt.label}
                  </span>
                  <span className="pl-6 text-xs text-[#526c66]">{areaQuotaText(opt.info)}</span>
                  {opt.gate && (
                    <span className="pl-6 text-xs text-[#526c66]">Gerbang: {opt.gate}</span>
                  )}
                </label>
              )
            })}
          </div>
        </fieldset>
      )}
    </div>
  )
}
