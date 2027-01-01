import { IconPlus, IconTrash } from '@tabler/icons-react'

import { Button } from '@/components/ui/button'
import { FieldError } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import type { EventLink } from '@/lib/api/models/admin-event'
import {
  DEFAULT_EVENT_CTA_TEXT,
  DEFAULT_EVENT_THEME_COLOR,
  EVENT_CUSTOM_LIMITS,
  THEME_COLOR_PRESETS,
  isValidHexColor,
  themeColorError,
} from '@/lib/event-customization'
import { cn } from '@/lib/utils'

interface EventCustomizationFieldsProps {
  themeColor: string
  ctaText: string
  extraLinks: EventLink[]
  ticketHolderInfo: string
  onThemeColorChange: (value: string) => void
  onCtaTextChange: (value: string) => void
  onExtraLinksChange: (links: EventLink[]) => void
  onTicketHolderInfoChange: (value: string) => void
}

export function EventCustomizationFields({
  themeColor,
  ctaText,
  extraLinks,
  ticketHolderInfo,
  onThemeColorChange,
  onCtaTextChange,
  onExtraLinksChange,
  onTicketHolderInfoChange,
}: EventCustomizationFieldsProps) {
  const pickerColor = isValidHexColor(themeColor) ? themeColor : DEFAULT_EVENT_THEME_COLOR
  const colorError = themeColorError(themeColor)

  function updateLink(index: number, patch: Partial<EventLink>) {
    onExtraLinksChange(extraLinks.map((item, i) => (i === index ? { ...item, ...patch } : item)))
  }

  function removeLink(index: number) {
    onExtraLinksChange(extraLinks.filter((_, i) => i !== index))
  }

  function addLink() {
    if (extraLinks.length >= EVENT_CUSTOM_LIMITS.extraLinks) return
    onExtraLinksChange([...extraLinks, { label: '', url: '' }])
  }

  return (
    <fieldset className="grid min-w-0 gap-4 border-y py-5">
      <legend className="px-1 text-sm font-semibold">Kustomisasi halaman &amp; tiket</legend>

      <div className="grid gap-2">
        <span className="text-sm font-medium">Warna aksen halaman (opsional)</span>
        <div className="flex flex-wrap items-center gap-2">
          {THEME_COLOR_PRESETS.map((preset) => (
            <Button
              key={preset.value}
              type="button"
              title={preset.name}
              aria-label={`Pilih warna ${preset.name}`}
              onClick={() => onThemeColorChange(preset.value)}
              aria-pressed={themeColor.toLowerCase() === preset.value}
              className={cn(
                'size-7 rounded-full border border-border p-0',
                themeColor.toLowerCase() === preset.value &&
                  'ring-2 ring-foreground ring-offset-2 ring-offset-background',
              )}
              style={{ backgroundColor: preset.value }}
            />
          ))}
          <input
            type="color"
            aria-label="Pilih warna kustom"
            value={pickerColor}
            onChange={(e) => onThemeColorChange(e.target.value)}
            className="h-8 w-10 cursor-pointer rounded border bg-background p-0.5"
          />
          <Input
            aria-label="Kode warna hex"
            aria-invalid={Boolean(colorError)}
            aria-describedby="theme-color-help"
            value={themeColor}
            onChange={(e) => onThemeColorChange(e.target.value)}
            placeholder={DEFAULT_EVENT_THEME_COLOR}
            maxLength={7}
            pattern="^#[0-9a-fA-F]{6}$"
            title="Gunakan kode warna hex 6 digit, misalnya #086451."
            className="w-32 font-mono"
          />
          {themeColor && (
            <Button type="button" variant="ghost" size="sm" onClick={() => onThemeColorChange('')}>
              Reset
            </Button>
          )}
        </div>
        <div id="theme-color-help">
          {colorError ? (
            <FieldError>{colorError}</FieldError>
          ) : (
            <p className="text-xs text-muted-foreground">
              Teks tombol selalu putih, jadi gunakan warna yang cukup gelap.
            </p>
          )}
        </div>
      </div>

      <label>
        Teks tombol daftar (opsional)
        <Input
          value={ctaText}
          onChange={(e) => onCtaTextChange(e.target.value)}
          maxLength={EVENT_CUSTOM_LIMITS.ctaText}
          placeholder={DEFAULT_EVENT_CTA_TEXT}
        />
      </label>

      <div className="grid gap-2">
        <div className="flex items-center justify-between gap-2">
          <span className="text-sm font-medium">
            Tautan informasi tambahan (HTTPS, maks. {EVENT_CUSTOM_LIMITS.extraLinks})
          </span>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={addLink}
            disabled={extraLinks.length >= EVENT_CUSTOM_LIMITS.extraLinks}
          >
            <IconPlus size={16} aria-hidden />
            Tambah tautan
          </Button>
        </div>
        {extraLinks.length === 0 ? (
          <p className="text-xs text-muted-foreground">
            Tambahkan tautan panduan, grup pengumuman, atau referensi pendukung (hanya HTTPS).
          </p>
        ) : (
          <div className="grid gap-2">
            {extraLinks.map((link, index) => (
              <div
                key={index}
                className="grid grid-cols-[minmax(0,1fr)] gap-2 @xl:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)_auto]"
              >
                <Input
                  value={link.label}
                  onChange={(e) => updateLink(index, { label: e.target.value })}
                  maxLength={EVENT_CUSTOM_LIMITS.linkLabel}
                  placeholder="Label tautan"
                  required
                />
                <Input
                  type="url"
                  value={link.url}
                  onChange={(e) => updateLink(index, { url: e.target.value })}
                  maxLength={EVENT_CUSTOM_LIMITS.linkUrl}
                  placeholder="https://..."
                  pattern="https://.+"
                  title="Tautan harus diawali dengan https://"
                  required
                />
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label={`Hapus tautan ${index + 1}`}
                  onClick={() => removeLink(index)}
                >
                  <IconTrash size={16} aria-hidden />
                </Button>
              </div>
            ))}
          </div>
        )}
      </div>

      <label>
        Informasi khusus pemegang tiket (opsional)
        <Textarea
          value={ticketHolderInfo}
          onChange={(e) => onTicketHolderInfoChange(e.target.value)}
          maxLength={EVENT_CUSTOM_LIMITS.ticketHolderInfo}
          rows={4}
          placeholder="Contoh: Petunjuk parkir khusus, kode Wi-Fi, atau tautan grup peserta."
          className="min-h-24"
        />
        <span className="text-xs font-normal text-muted-foreground">
          Hanya ditampilkan pada tiket atau akun pemegang tiket terverifikasi, bukan di halaman
          publik.
        </span>
      </label>
    </fieldset>
  )
}
