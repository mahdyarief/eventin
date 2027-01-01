import * as React from 'react'

import { cn } from '@/lib/utils'

// Keeps the row action visible while the rest of a wide table scrolls under it.
const stickyEnd = 'sticky right-0 shadow-[-1px_0_0_var(--border)]'

function Table({
  className,
  containerClassName,
  ...props
}: React.ComponentProps<'table'> & { containerClassName?: string }) {
  return (
    <div
      data-slot="table-container"
      className={cn('overflow-x-auto rounded-xl border', containerClassName)}
    >
      <table
        data-slot="table"
        className={cn('w-full border-collapse text-left text-sm', className)}
        {...props}
      />
    </div>
  )
}

function TableHeader({ className, ...props }: React.ComponentProps<'thead'>) {
  return (
    <thead
      data-slot="table-header"
      className={cn('border-b bg-muted text-xs text-muted-foreground', className)}
      {...props}
    />
  )
}

function TableBody({ className, ...props }: React.ComponentProps<'tbody'>) {
  return <tbody data-slot="table-body" className={cn('divide-y', className)} {...props} />
}

function TableRow({ className, ...props }: React.ComponentProps<'tr'>) {
  return <tr data-slot="table-row" className={className} {...props} />
}

function TableHead({
  className,
  sticky,
  ...props
}: React.ComponentProps<'th'> & { sticky?: boolean }) {
  return (
    <th
      scope="col"
      data-slot="table-head"
      className={cn('px-4 py-3 font-medium', sticky && [stickyEnd, 'bg-muted'], className)}
      {...props}
    />
  )
}

function TableCell({
  className,
  sticky,
  ...props
}: React.ComponentProps<'td'> & { sticky?: boolean }) {
  return (
    <td
      data-slot="table-cell"
      className={cn('px-4 py-3', sticky && [stickyEnd, 'bg-card'], className)}
      {...props}
    />
  )
}

export { Table, TableBody, TableCell, TableHead, TableHeader, TableRow }
