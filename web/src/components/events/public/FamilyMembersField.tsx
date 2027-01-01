import { IconPlus, IconTrash } from '@tabler/icons-react'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

export interface FamilyMemberDraft {
  name: string
  area: '' | 'ikhwan' | 'akhwat'
}

interface FamilyMembersFieldProps {
  members: FamilyMemberDraft[]
  maxAdditional: number
  inputClassName: string
  enableAreaQuota?: boolean
  defaultArea?: '' | 'ikhwan' | 'akhwat'
  ikhwanFull?: boolean
  akhwatFull?: boolean
  remainingSeats?: number
  onChange: (members: FamilyMemberDraft[]) => void
}

function AreaToggle({
  value,
  memberNumber,
  ikhwanFull,
  akhwatFull,
  onSelect,
}: {
  value: '' | 'ikhwan' | 'akhwat'
  memberNumber: number
  ikhwanFull?: boolean
  akhwatFull?: boolean
  onSelect: (area: 'ikhwan' | 'akhwat') => void
}) {
  return (
    <div
      role="group"
      aria-label={`Area anggota #${memberNumber}`}
      className="mt-1.5 inline-flex overflow-hidden rounded-lg border border-input bg-card p-0.5 text-xs font-bold"
    >
      {(
        [
          { value: 'ikhwan' as const, label: 'Ikhwan', disabled: Boolean(ikhwanFull) },
          { value: 'akhwat' as const, label: 'Akhwat', disabled: Boolean(akhwatFull) },
        ] as const
      ).map((opt) => {
        const active = value === opt.value
        return (
          <Button
            key={opt.value}
            type="button"
            variant={active ? 'primary' : 'ghost'}
            size="xs"
            disabled={opt.disabled}
            aria-pressed={active}
            onClick={() => onSelect(opt.value)}
            className={`h-7 rounded-md px-2.5 text-xs font-bold ${
              active ? 'bg-primary text-primary-foreground hover:bg-primary/90' : 'text-foreground'
            }`}
          >
            {opt.label}
          </Button>
        )
      })}
    </div>
  )
}

export function FamilyMembersField({
  members,
  maxAdditional,
  inputClassName,
  enableAreaQuota = false,
  defaultArea = '',
  ikhwanFull = false,
  akhwatFull = false,
  remainingSeats,
  onChange,
}: FamilyMembersFieldProps) {
  function updateMember(index: number, patch: Partial<FamilyMemberDraft>) {
    onChange(members.map((item, i) => (i === index ? { ...item, ...patch } : item)))
  }

  function removeMember(index: number) {
    onChange(members.filter((_, i) => i !== index))
  }

  function pickDefaultArea(): '' | 'ikhwan' | 'akhwat' {
    if (!enableAreaQuota) return ''
    if (defaultArea === 'ikhwan' && !ikhwanFull) return 'ikhwan'
    if (defaultArea === 'akhwat' && !akhwatFull) return 'akhwat'
    return ''
  }

  function addMember() {
    if (members.length >= maxAdditional) return
    onChange([...members, { name: '', area: pickDefaultArea() }])
  }

  const canAdd = members.length < maxAdditional
  const seatShortage = Math.max(0, members.length - maxAdditional)
  const totalRequested = 1 + members.length

  return (
    <div className="space-y-3 rounded-2xl border border-border bg-muted/50 p-4">
      <div className="flex items-center justify-between gap-2">
        <div>
          <p className="text-sm font-bold text-foreground">Anggota keluarga tambahan</p>
          <p className="text-xs text-muted-foreground">
            Setiap anggota mendapat QR dan kode masuk terpisah.
          </p>
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={addMember}
          disabled={!canAdd}
          className="shrink-0 border-primary bg-card text-xs font-bold text-primary hover:bg-accent hover:text-primary"
        >
          <IconPlus size={15} aria-hidden />
          Tambah
        </Button>
      </div>

      {seatShortage > 0 && (
        <p
          role="alert"
          className="rounded-lg bg-destructive-soft p-2.5 text-xs font-medium text-destructive"
        >
          {remainingSeats != null && remainingSeats < totalRequested
            ? `Kursi tersisa hanya ${remainingSeats} (kurang ${seatShortage} kursi untuk ${totalRequested} peserta). Hapus ${seatShortage} anggota tambahan sebelum mengirim.`
            : `Jumlah peserta melebihi batas ${1 + maxAdditional} tiket per email. Hapus ${seatShortage} anggota tambahan sebelum mengirim.`}
        </p>
      )}

      {members.length > 0 && (
        <div className="space-y-2.5">
          {members.map((member, index) => (
            <div key={index} className="space-y-1">
              <div className="flex items-end gap-2">
                <div className="min-w-0 flex-1">
                  <Label htmlFor={`family-member-${index}`} className="text-sm font-bold">
                    Nama anggota #{index + 2}
                  </Label>
                  <Input
                    id={`family-member-${index}`}
                    className={inputClassName}
                    value={member.name}
                    onChange={(e) => updateMember(index, { name: e.target.value })}
                    required
                    maxLength={150}
                    pattern=".*\S.*"
                    placeholder="Nama lengkap anggota"
                  />
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="icon"
                  aria-label={`Hapus anggota #${index + 2}`}
                  onClick={() => removeMember(index)}
                  className="mb-1 size-11 shrink-0 rounded-xl border-border bg-card text-destructive hover:bg-destructive-soft hover:text-destructive"
                >
                  <IconTrash size={17} aria-hidden />
                </Button>
              </div>
              {enableAreaQuota && (
                <AreaToggle
                  value={member.area}
                  memberNumber={index + 2}
                  ikhwanFull={ikhwanFull}
                  akhwatFull={akhwatFull}
                  onSelect={(area) => updateMember(index, { area })}
                />
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
