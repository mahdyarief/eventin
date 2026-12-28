import {
  IconAward,
  IconExternalLink,
  IconPencil,
  IconPlus,
  IconSearch,
  IconTrash,
} from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { MoreHorizontal } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSeries } from '@/lib/api/models/series'
import { seriesQueries } from '@/lib/api/queries/series'

import { SeriesFormDialog } from './SeriesFormDialog'

const PAGE_SIZE = 20

export function SeriesPage() {
  const navigate = useNavigate()
  const [search, setSearch] = useState('')
  const [offset, setOffset] = useState(0)
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<EventSeries | null>(null)

  const listQuery = useQuery(
    seriesQueries.list({
      search: search.trim() || undefined,
      limit: PAGE_SIZE,
      offset,
    }),
  )
  const deleteMut = useMutation(seriesQueries.delete())

  const items = listQuery.data?.data ?? []
  const total = listQuery.data?.metadata?.total ?? items.length
  const hasPrev = offset > 0
  const hasNext = offset + PAGE_SIZE < total

  const openCreate = () => {
    setEditing(null)
    setDialogOpen(true)
  }

  const openEdit = (series: EventSeries) => {
    setEditing(series)
    setDialogOpen(true)
  }

  const handleDelete = (series: EventSeries) => {
    if (
      !window.confirm(
        `Hapus seri "${series.title}"? Seri yang memiliki riwayat selesai, check-in, atau sertifikat akan ditolak server.`,
      )
    ) {
      return
    }
    deleteMut.mutate(series.id, {
      onSuccess: () => toast.success('Seri kajian dihapus.'),
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="min-w-0">
          <h1 className="text-2xl font-semibold tracking-tight">Kajian berseri & sertifikat</h1>
          <p className="mt-0.5 text-sm text-muted-foreground">
            Kelompokkan pertemuan berseri, kelola silabus & materi, pantau matriks kehadiran, dan
            terbitkan sertifikat PDF.
          </p>
        </div>
        <Button className="shrink-0" onClick={openCreate}>
          <IconPlus className="mr-1.5 size-4" />
          Seri baru
        </Button>
      </div>

      <Card>
        <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 sm:flex-row sm:items-center">
          <div>
            <CardTitle className="text-base">Daftar seri</CardTitle>
            <CardDescription className="tabular-nums">{total} seri kajian</CardDescription>
          </div>
          <div className="relative w-full sm:w-72">
            <IconSearch className="pointer-events-none absolute top-2.5 left-2.5 size-4 text-muted-foreground" />
            <Input
              className="pl-8"
              placeholder="Cari judul atau slug seri..."
              value={search}
              onChange={(e) => {
                setSearch(e.target.value)
                setOffset(0)
              }}
            />
          </div>
        </CardHeader>

        <CardContent className="space-y-3 p-5">
          {listQuery.isLoading ? (
            <p className="py-10 text-center text-sm text-muted-foreground">Memuat daftar seri...</p>
          ) : null}

          {listQuery.isError ? (
            <div className="flex flex-col items-center gap-2 py-10 text-center">
              <p className="text-sm text-destructive">{axiosErrorMessage(listQuery.error)}</p>
              <Button size="sm" variant="outline" onClick={() => void listQuery.refetch()}>
                Coba lagi
              </Button>
            </div>
          ) : null}

          {!listQuery.isLoading && !listQuery.isError && items.length === 0 ? (
            <div className="flex flex-col items-center justify-center rounded-lg border border-dashed py-14 text-center">
              <IconAward className="mb-3 size-10 text-muted-foreground/60" />
              <p className="text-sm font-medium">
                {search.trim() ? 'Tidak ada seri yang cocok.' : 'Belum ada seri kajian.'}
              </p>
              <p className="mt-1 text-xs text-muted-foreground">
                {search.trim()
                  ? 'Coba kata kunci pencarian lain.'
                  : 'Buat seri kajian pertama Anda untuk menghubungkan beberapa pertemuan.'}
              </p>
            </div>
          ) : null}

          {!listQuery.isLoading && !listQuery.isError && items.length > 0 ? (
            <div className="divide-y rounded-lg border">
              {items.map((item) => (
                <div
                  key={item.id}
                  className="flex flex-wrap items-center justify-between gap-3 px-4 py-3 hover:bg-muted/20"
                >
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Link
                        to="/series/$seriesId"
                        params={{ seriesId: item.id }}
                        search={{ tab: 'meetings' }}
                        className="truncate text-sm font-semibold hover:underline"
                      >
                        {item.title}
                      </Link>
                      <Badge
                        variant="outline"
                        className={
                          item.is_public
                            ? 'border-teal-300 bg-teal-50 text-teal-800 dark:border-teal-800 dark:bg-teal-950/40 dark:text-teal-300'
                            : 'text-muted-foreground'
                        }
                      >
                        {item.is_public ? 'Publik' : 'Tersembunyi'}
                      </Badge>
                      <Badge variant="outline" className="tabular-nums">
                        Ambang {item.certificate_threshold_percent}%
                      </Badge>
                    </div>
                    <p className="truncate text-xs text-muted-foreground tabular-nums">
                      Slug: <code>{item.slug}</code> · {item.events_count} pertemuan ·{' '}
                      {item.certificates_count} sertifikat
                    </p>
                  </div>

                  <div className="flex shrink-0 items-center gap-2">
                    <Button size="sm" variant="outline" asChild>
                      <Link
                        to="/series/$seriesId"
                        params={{ seriesId: item.id }}
                        search={{ tab: 'meetings' }}
                      >
                        Kelola
                      </Link>
                    </Button>
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button
                          size="sm"
                          variant="ghost"
                          className="px-2"
                          aria-label={`Menu aksi untuk ${item.title}`}
                        >
                          <MoreHorizontal />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" className="w-44">
                        <DropdownMenuGroup>
                          <DropdownMenuItem asChild>
                            <Link
                              to="/series/$seriesId"
                              params={{ seriesId: item.id }}
                              search={{ tab: 'meetings' }}
                            >
                              <IconExternalLink className="size-4" />
                              Buka detail
                            </Link>
                          </DropdownMenuItem>
                          <DropdownMenuItem onSelect={() => openEdit(item)}>
                            <IconPencil className="size-4" />
                            Edit metadata
                          </DropdownMenuItem>
                        </DropdownMenuGroup>
                        <DropdownMenuSeparator />
                        <DropdownMenuGroup>
                          <DropdownMenuItem
                            variant="destructive"
                            onSelect={() => handleDelete(item)}
                          >
                            <IconTrash className="size-4" />
                            Hapus seri
                          </DropdownMenuItem>
                        </DropdownMenuGroup>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </div>
                </div>
              ))}
            </div>
          ) : null}

          {!listQuery.isLoading && total > PAGE_SIZE ? (
            <div className="flex flex-wrap items-center justify-between gap-2 pt-2 text-xs text-muted-foreground">
              <span className="tabular-nums">
                Menampilkan {offset + 1}–{Math.min(offset + items.length, total)} dari {total} seri
              </span>
              <div className="flex items-center gap-2">
                <Button
                  size="sm"
                  variant="outline"
                  disabled={!hasPrev}
                  onClick={() => setOffset((prev) => Math.max(0, prev - PAGE_SIZE))}
                >
                  Sebelumnya
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  disabled={!hasNext}
                  onClick={() => setOffset((prev) => prev + PAGE_SIZE)}
                >
                  Berikutnya
                </Button>
              </div>
            </div>
          ) : null}
        </CardContent>
      </Card>

      {dialogOpen ? (
        <SeriesFormDialog
          open={dialogOpen}
          series={editing}
          onClose={() => setDialogOpen(false)}
          onSaved={(saved) => {
            if (!editing) {
              void navigate({
                to: '/series/$seriesId',
                params: { seriesId: saved.id },
                search: { tab: 'meetings' },
              })
            }
          }}
        />
      ) : null}
    </div>
  )
}
