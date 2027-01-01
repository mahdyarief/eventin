import type { ComponentProps } from 'react'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/** Full-width main action of a public card, sized for thumbs. */
export function PublicAction({ className, ...props }: ComponentProps<typeof Button>) {
  return (
    <Button
      className={cn('h-auto min-h-12 w-full rounded-xl px-4 text-base font-bold', className)}
      {...props}
    />
  )
}

/** Quiet way out or alternative below a PublicAction. */
export function PublicTextAction({ className, ...props }: ComponentProps<typeof Button>) {
  return (
    <PublicAction
      variant="ghost"
      className={cn('min-h-11 text-sm text-primary', className)}
      {...props}
    />
  )
}
