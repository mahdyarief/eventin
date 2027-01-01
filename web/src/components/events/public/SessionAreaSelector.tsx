import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { EventSession } from '@/lib/api/models/admin-event'
import type { PublicEvent } from '@/lib/api/queries/public-events'

const ALL_SESSIONS_VALUE = '__all__'

interface SessionAreaSelectorProps {
  event: PublicEvent
  sessionId: string
  area: '' | 'ikhwan' | 'akhwat'
  onSessionChange: (sessionId: string) => void
  onAreaChange: (area: '' | 'ikhwan' | 'akhwat') => void
  /** The waitlist is for full groups, so they stay selectable there. */
  allowFull?: boolean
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
  onSessionChange,
  onAreaChange,
  allowFull = false,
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
        <div className="space-y-1.5">
          <label htmlFor="public-session-select" className="block text-sm font-bold">
            Pilihan sesi <span className="font-normal text-muted-foreground">(opsional)</span>
          </label>
          <Select
            value={sessionId || ALL_SESSIONS_VALUE}
            onValueChange={(value) => onSessionChange(value === ALL_SESSIONS_VALUE ? '' : value)}
          >
            <SelectTrigger
              id="public-session-select"
              size="lg"
              className="h-12 w-full rounded-xl border-input bg-card px-3.5 text-base font-normal text-foreground focus-visible:border-primary focus-visible:ring-primary/20"
            >
              <SelectValue placeholder="Seluruh sesi acara" />
            </SelectTrigger>
            <SelectContent className="rounded-xl border-input bg-card text-foreground">
              <SelectItem value={ALL_SESSIONS_VALUE}>Seluruh sesi acara</SelectItem>
              {sessions.map((session) => {
                const full =
                  session.capacity != null && session.capacity - (session.registered ?? 0) <= 0
                return (
                  <SelectItem key={session.id} value={session.id} disabled={full && !allowFull}>
                    {session.title}
                    {session.gate ? ` · ${session.gate}` : ''}
                    {sessionQuotaLabel(session)}
                  </SelectItem>
                )
              })}
            </SelectContent>
          </Select>
        </div>
      )}

      {showArea && (
        <fieldset className="space-y-2">
          <legend className="text-sm font-bold">
            Jenis kelamin <span className="text-destructive">*</span>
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
              const disabled = opt.info.full && !allowFull
              return (
                <label
                  key={opt.value}
                  className={`flex cursor-pointer flex-col gap-0.5 rounded-xl border px-3.5 py-2.5 text-sm transition ${
                    selected
                      ? 'border-primary bg-accent text-foreground'
                      : 'border-input bg-card text-foreground'
                  } ${disabled ? 'cursor-not-allowed opacity-55' : ''}`}
                >
                  <span className="flex items-center gap-2 font-bold">
                    <input
                      type="radio"
                      name="registration-area"
                      value={opt.value}
                      required
                      disabled={disabled}
                      checked={selected}
                      onChange={() => onAreaChange(opt.value)}
                      className="accent-primary"
                    />
                    {opt.label}
                  </span>
                  <span className="pl-6 text-xs text-muted-foreground">
                    {areaQuotaText(opt.info)}
                  </span>
                  {opt.gate && (
                    <span className="pl-6 text-xs text-muted-foreground">Gerbang: {opt.gate}</span>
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
