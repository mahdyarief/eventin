import { IconSearch } from '@tabler/icons-react'

import { Button } from '@/components/ui/button'
import { Input, InputWrapper } from '@/components/ui/input'
import type { StorefrontChip } from '@/lib/storefront'

const chips: { value: StorefrontChip; label: string }[] = [
  { value: 'all', label: 'Semua' },
  { value: 'open', label: 'Dibuka' },
  { value: 'soon', label: 'Segera' },
  { value: 'series', label: 'Kajian berseri' },
  { value: 'this_month', label: 'Bulan ini' },
]

export function StorefrontToolbar({
  query,
  onQueryChange,
  chip,
  onChipChange,
  resultCount,
}: {
  query: string
  onQueryChange: (query: string) => void
  chip: StorefrontChip
  onChipChange: (chip: StorefrontChip) => void
  resultCount: number
}) {
  return (
    <div className="mb-6 grid gap-4">
      <InputWrapper variant="lg" className="sm:max-w-sm">
        <IconSearch aria-hidden />
        <Input
          type="search"
          aria-label="Cari acara, pemateri, atau lokasi"
          placeholder="Cari acara, pemateri, atau lokasi"
          value={query}
          onChange={(e) => onQueryChange(e.target.value)}
        />
      </InputWrapper>
      <div className="flex flex-wrap items-center gap-2" aria-label="Saring acara" role="group">
        {chips.map(({ value, label }) => (
          <Button
            key={value}
            type="button"
            radius="full"
            size="lg"
            className="min-h-11"
            variant={chip === value ? 'primary' : 'outline'}
            aria-pressed={chip === value}
            onClick={() => onChipChange(value)}
          >
            {label}
          </Button>
        ))}
        <p role="status" className="ms-auto text-sm text-muted-foreground">
          {resultCount} acara
        </p>
      </div>
    </div>
  )
}
