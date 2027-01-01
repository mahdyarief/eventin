import type { Row, RowData } from '@tanstack/react-table'

import { Checkbox } from '@/components/ui/checkbox'
import { useDataGrid } from '@/components/ui/data-grid'
import { cn } from '@/lib/utils'

export function DataGridTableRowSelect<TData extends RowData>({
  row,
  size,
}: {
  row: Row<any, TData>
  size?: 'sm' | 'md' | 'lg'
}) {
  return (
    <>
      <div
        className={cn(
          'bg-primary absolute start-0 top-0 bottom-0 hidden w-[2px]',
          row.getIsSelected() && 'block',
        )}
      ></div>
      <Checkbox
        checked={row.getIsSelected()}
        onCheckedChange={(value) => row.toggleSelected(!!value)}
        aria-label="Pilih baris"
        size={size ?? 'sm'}
        className="align-[inherit]"
      />
    </>
  )
}

export function DataGridTableRowSelectAll({ size }: { size?: 'sm' | 'md' | 'lg' }) {
  const { table, recordCount, isLoading } = useDataGrid()

  return (
    <Checkbox
      checked={
        table.getIsAllPageRowsSelected() || (table.getIsSomePageRowsSelected() && 'indeterminate')
      }
      disabled={isLoading || recordCount === 0}
      onCheckedChange={(value) => table.toggleAllPageRowsSelected(!!value)}
      aria-label="Pilih semua"
      size={size}
      className="align-[inherit]"
    />
  )
}
