import { IconSearch } from '@tabler/icons-react'
import type { Ref } from 'react'

import { Button } from '@/components/ui/button'
import { Input, InputWrapper } from '@/components/ui/input'
import type { StorefrontChip } from '@/lib/storefront'

const chips: { value: StorefrontChip; label: string }[] = [
  { value: 'all', label: 'Semua' },
  { value: 'open', label: 'Terbuka' },
  { value: 'soon', label: 'Segera dibuka' },
  { value: 'series', label: 'Kajian berseri' },
  { value: 'this_month', label: 'Bulan ini' },
]

export function StorefrontToolbar({
  query,
  onQueryChange,
  chip,
  onChipChange,
  resultCount,
  inputRef,
}: {
  query: string
  onQueryChange: (query: string) => void
  chip: StorefrontChip
  onChipChange: (chip: StorefrontChip) => void
  resultCount: number
  inputRef?: Ref<HTMLInputElement>
}) {
  return (
    <div className="mb-6 flex flex-col gap-3 lg:flex-row lg:items-center lg:gap-4">
      <InputWrapper variant="lg" className="sm:max-w-sm lg:w-72 lg:shrink-0">
        <IconSearch aria-hidden />
        <Input
          ref={inputRef}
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
      </div>
      <p role="status" className="text-sm whitespace-nowrap text-muted-foreground">
        {resultCount} acara
      </p>
    </div>
  )
}
