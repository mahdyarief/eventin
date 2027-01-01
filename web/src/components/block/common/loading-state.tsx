import { Skeleton } from '@/components/ui/skeleton'
import { cn } from '@/lib/utils'

interface LoadingStateProps {
  /** What is loading; read out by screen readers in place of the placeholder rows. */
  label: string
  rows?: number
  className?: string
}

export function LoadingState({ label, rows = 3, className }: LoadingStateProps) {
  return (
    <div role="status" className={cn('grid w-full gap-2', className)}>
      <span className="sr-only">{label}</span>
      {Array.from({ length: rows }, (_, index) => (
        <Skeleton key={index} className="h-12 rounded-lg" />
      ))}
    </div>
  )
}
