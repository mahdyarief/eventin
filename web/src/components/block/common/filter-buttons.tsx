import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

interface FilterButtonsProps<T extends string | undefined> {
  label: string
  items: ReadonlyArray<readonly [T, string]>
  active: T
  onSelect: (value: T) => void
  disabled?: boolean
  className?: string
}

/** One-of-many choice shown as buttons. Use Tabs when each choice owns a tab panel. */
export function FilterButtons<T extends string | undefined>({
  label,
  items,
  active,
  onSelect,
  disabled,
  className,
}: FilterButtonsProps<T>) {
  return (
    <div role="group" aria-label={label} className={cn('flex flex-wrap gap-1.5', className)}>
      {items.map(([value, title]) => (
        <Button
          key={title}
          type="button"
          size="sm"
          aria-pressed={active === value}
          variant={active === value ? 'primary' : 'outline'}
          disabled={disabled}
          onClick={() => onSelect(value)}
        >
          {title}
        </Button>
      ))}
    </div>
  )
}
