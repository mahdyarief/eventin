import { ArrowDown, ArrowUp, MoreHorizontal, Trash2 } from 'lucide-react'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import {
  FORM_FIELD_TYPE_LABELS,
  OPTION_FIELD_TYPES,
  type ConditionOperator,
  type EligibilityOperator,
  type FormFieldType,
} from '@/lib/api/models/event-form'

import { slugifyFieldKey, type DraftFormField } from './event-form-draft'

const selectClass =
  'h-9 w-full rounded-md border border-input bg-background px-3 text-sm outline-none focus:border-ring focus:ring-2 focus:ring-ring/20'

export function EventFormFieldCard({
  item,
  index,
  total,
  otherKeys,
  onChange,
  onMove,
  onRemove,
}: {
  item: DraftFormField
  index: number
  total: number
  otherKeys: { field_key: string; label: string }[]
  onChange: (patch: Partial<DraftFormField>) => void
  onMove: (delta: -1 | 1) => void
  onRemove: () => void
}) {
  const needsOptions = OPTION_FIELD_TYPES.has(item.field_type)
  const isNumber = item.field_type === 'number'
  const showValueInput = item.showIfField && item.showIfOperator !== 'not_empty'

  return (
    <div className="space-y-4 rounded-xl border bg-card p-4">
      <div className="flex items-center justify-between gap-2">
        <span className="text-sm font-semibold">Pertanyaan {index + 1}</span>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="px-2"
              aria-label={`Menu aksi pertanyaan ${index + 1}`}
            >
              <MoreHorizontal />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-44">
            <DropdownMenuGroup>
              <DropdownMenuItem disabled={index === 0} onSelect={() => onMove(-1)}>
                <ArrowUp />
                Pindahkan ke atas
              </DropdownMenuItem>
              <DropdownMenuItem disabled={index === total - 1} onSelect={() => onMove(1)}>
                <ArrowDown />
                Pindahkan ke bawah
              </DropdownMenuItem>
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              <DropdownMenuItem variant="destructive" onSelect={onRemove}>
                <Trash2 />
                Hapus pertanyaan
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      <div className="grid gap-3 sm:grid-cols-2">
        <label className="grid gap-1 text-xs font-medium">
          Label pertanyaan
          <Input
            required
            maxLength={200}
            value={item.label}
            placeholder="Contoh: Membawa anak?"
            onChange={(e) => {
              const label = e.target.value
              const patch: Partial<DraftFormField> = { label }
              if (!item.field_key) patch.field_key = slugifyFieldKey(label)
              onChange(patch)
            }}
          />
        </label>
        <label className="grid gap-1 text-xs font-medium">
          Kunci (field key)
          <Input
            required
            maxLength={64}
            pattern="^[a-z][a-z0-9_]{0,63}$"
            value={item.field_key}
            placeholder="bawa_anak"
            onChange={(e) => onChange({ field_key: e.target.value.toLowerCase() })}
          />
        </label>
      </div>

      <div className="grid gap-3 sm:grid-cols-2">
        <label className="grid gap-1 text-xs font-medium">
          Jenis input
          <select
            className={selectClass}
            value={item.field_type}
            onChange={(e) => {
              const nextType = e.target.value as FormFieldType
              onChange({
                field_type: nextType,
                eligibilityOperator:
                  nextType !== 'number' &&
                  (item.eligibilityOperator === 'min' || item.eligibilityOperator === 'max')
                    ? ''
                    : item.eligibilityOperator,
              })
            }}
          >
            {(Object.entries(FORM_FIELD_TYPE_LABELS) as [FormFieldType, string][]).map(
              ([value, label]) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ),
            )}
          </select>
        </label>
        <label className="flex items-center gap-2 self-end pb-2 text-sm">
          <input
            type="checkbox"
            checked={item.required}
            onChange={(e) => onChange({ required: e.target.checked })}
          />
          Wajib diisi
        </label>
      </div>

      <div className="grid gap-3 sm:grid-cols-2">
        <label className="grid gap-1 text-xs font-medium">
          Placeholder (opsional)
          <Input
            maxLength={200}
            value={item.placeholder}
            onChange={(e) => onChange({ placeholder: e.target.value })}
          />
        </label>
        <label className="grid gap-1 text-xs font-medium">
          Keterangan bantuan (opsional)
          <Input
            maxLength={500}
            value={item.help_text}
            onChange={(e) => onChange({ help_text: e.target.value })}
          />
        </label>
      </div>

      {needsOptions && (
        <label className="grid gap-1 text-xs font-medium">
          Pilihan (satu per baris)
          <textarea
            className="min-h-20 w-full rounded-md border border-input bg-background px-3 py-2 text-sm outline-none focus:border-ring focus:ring-2 focus:ring-ring/20"
            value={item.optionsText}
            placeholder={'Ikhwan\nAkhwat'}
            onChange={(e) => onChange({ optionsText: e.target.value })}
          />
        </label>
      )}

      {otherKeys.length > 0 && (
        <div className="grid gap-3 rounded-lg bg-muted/50 p-3 sm:grid-cols-3">
          <label className="grid gap-1 text-xs font-medium">
            Tampilkan jika (show_if)
            <select
              className={selectClass}
              value={item.showIfField}
              onChange={(e) => onChange({ showIfField: e.target.value })}
            >
              <option value="">Selalu tampil</option>
              {otherKeys.map((other) => (
                <option key={other.field_key} value={other.field_key}>
                  {other.label || other.field_key}
                </option>
              ))}
            </select>
          </label>
          {item.showIfField && (
            <label className="grid gap-1 text-xs font-medium">
              Operator
              <select
                className={selectClass}
                value={item.showIfOperator}
                onChange={(e) => onChange({ showIfOperator: e.target.value as ConditionOperator })}
              >
                <option value="eq">Sama dengan</option>
                <option value="neq">Tidak sama dengan</option>
                <option value="in">Salah satu (pisah koma)</option>
                <option value="not_empty">Tidak kosong</option>
              </select>
            </label>
          )}
          {showValueInput && (
            <label className="grid gap-1 text-xs font-medium">
              Nilai
              <Input
                value={item.showIfValue}
                placeholder="yes / Ikhwan"
                onChange={(e) => onChange({ showIfValue: e.target.value })}
              />
            </label>
          )}
        </div>
      )}

      <div className="grid gap-3 rounded-lg bg-muted/50 p-3 sm:grid-cols-3">
        <label className="grid gap-1 text-xs font-medium">
          Aturan kelayakan
          <select
            className={selectClass}
            value={item.eligibilityOperator}
            onChange={(e) =>
              onChange({ eligibilityOperator: e.target.value as '' | EligibilityOperator })
            }
          >
            <option value="">Tidak ada</option>
            <option value="eq">Harus sama dengan</option>
            <option value="neq">Tidak boleh sama dengan</option>
            <option value="in">Harus salah satu (pisah koma)</option>
            {isNumber && <option value="min">Minimal angka</option>}
            {isNumber && <option value="max">Maksimal angka</option>}
          </select>
        </label>
        {item.eligibilityOperator && (
          <>
            <label className="grid gap-1 text-xs font-medium">
              Nilai batas
              <Input
                type={
                  item.eligibilityOperator === 'min' || item.eligibilityOperator === 'max'
                    ? 'number'
                    : 'text'
                }
                value={item.eligibilityValue}
                onChange={(e) => onChange({ eligibilityValue: e.target.value })}
              />
            </label>
            <label className="grid gap-1 text-xs font-medium">
              Pesan penolakan
              <Input
                maxLength={300}
                value={item.eligibilityMessage}
                placeholder="Contoh: Minimal berusia 17 tahun."
                onChange={(e) => onChange({ eligibilityMessage: e.target.value })}
              />
            </label>
          </>
        )}
      </div>
    </div>
  )
}
