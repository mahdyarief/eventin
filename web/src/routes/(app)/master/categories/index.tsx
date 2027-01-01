import { createFileRoute } from '@tanstack/react-router'

import CategoryTable from '@/components/block/master/category/table'

export const Route = createFileRoute('/(app)/master/categories/')({
  component: RouteComponent,
})

function RouteComponent() {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight">Kategori</h1>
        <p className="text-muted-foreground text-sm">
          Data induk yang dipakai bersama di aplikasi. Cari, tambah, atau ubah kategori di sini.
        </p>
      </div>

      <CategoryTable />
    </div>
  )
}
