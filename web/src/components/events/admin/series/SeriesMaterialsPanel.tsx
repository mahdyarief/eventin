import {
  IconDownload,
  IconExternalLink,
  IconFileText,
  IconPencil,
  IconPlus,
  IconTrash,
  IconVideo,
} from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { MoreHorizontal } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { toast } from 'sonner'

import { downloadBlob } from '@/components/events/admin/download-blob'
import {
  EventMaterialFormDialog,
  type MaterialFormPayload,
} from '@/components/events/admin/EventMaterialFormDialog'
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
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventMaterial, MaterialAccessPolicy } from '@/lib/api/models/material'
import type { EventSeries } from '@/lib/api/models/series'
import { materialQueries } from '@/lib/api/queries/materials'
import { seriesQueries } from '@/lib/api/queries/series'

import {
  ACCESS_POLICY_META,
  formatFileSize,
  getAccessPolicyMeta,
  MATERIAL_TYPE_LABEL,
} from './series-display'

type MaterialDialogState =
  | { mode: 'add'; eventId: string; nextOrder: number }
  | { mode: 'edit'; eventId: string; item: EventMaterial; nextOrder: number }

interface SeriesMaterialsPanelProps {
  series: EventSeries
}

export function SeriesMaterialsPanel({ series }: SeriesMaterialsPanelProps) {
  const materialsQuery = useQuery(seriesQueries.materials(series.id))
  const updateSeriesMut = useMutation(seriesQueries.update())
  const downloadFileMut = useMutation(materialQueries.downloadAdminFile())

  const [syllabus, setSyllabus] = useState(series.syllabus ?? '')
  const [typeFilter, setTypeFilter] = useState('all')
  const [policyFilter, setPolicyFilter] = useState('all')
  const [eventFilter, setEventFilter] = useState('all')
  const [dialogState, setDialogState] = useState<MaterialDialogState | null>(null)
  const [formError, setFormError] = useState('')

  const activeEventId = dialogState?.eventId ?? ''
  const createMut = useMutation(materialQueries.create(activeEventId))
  const updateMut = useMutation(materialQueries.update(activeEventId))
  const removeMut = useMutation(materialQueries.remove(activeEventId))

  const serverSyllabus = materialsQuery.data?.syllabus ?? series.syllabus ?? ''
  useEffect(() => {
    setSyllabus(serverSyllabus)
  }, [series.id, serverSyllabus])

  const groups = useMemo(() => materialsQuery.data?.groups ?? [], [materialsQuery.data?.groups])
  const syllabusDirty = syllabus !== serverSyllabus

  const filteredGroups = useMemo(() => {
    return groups
      .filter((group) => eventFilter === 'all' || group.event_id === eventFilter)
      .map((group) => {
        const filteredItems = group.materials.filter((item) => {
          const typeMatch = typeFilter === 'all' || item.material_type === typeFilter
          const policy = item.access_policy ?? 'attended'
          const policyMatch = policyFilter === 'all' || policy === policyFilter
          return typeMatch && policyMatch
        })
        return { ...group, filteredItems }
      })
  }, [groups, eventFilter, typeFilter, policyFilter])

  const handleSaveSyllabus = () => {
    updateSeriesMut.mutate(
      {
        id: series.id,
        body: {
          slug: series.slug,
          title: series.title,
          description: series.description,
          syllabus: syllabus.trim(),
          is_public: series.is_public ?? false,
          certificate_threshold_percent: series.certificate_threshold_percent,
          certificate_enabled: series.certificate_enabled,
          certificate_signer_name: series.certificate_signer_name,
          certificate_signer_title: series.certificate_signer_title,
          theme_color: series.theme_color,
        },
      },
      {
        onSuccess: () => toast.success('Silabus seri disimpan.'),
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  const handleQuickPolicy = (item: EventMaterial, nextPolicy: MaterialAccessPolicy) => {
    updateMut.mutate(
      {
        eventId: item.event_id,
        materialId: item.id,
        payload: {
          title: item.title,
          description: item.description,
          material_type: item.material_type,
          access_policy: nextPolicy,
          external_url: item.has_file ? '' : item.external_url,
          sort_order: item.sort_order,
        },
      },
      {
        onSuccess: () =>
          toast.success(`Kebijakan akses diubah ke ${ACCESS_POLICY_META[nextPolicy].shortLabel}.`),
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  const handleDialogSubmit = (payload: MaterialFormPayload) => {
    if (!dialogState) return
    setFormError('')
    if (dialogState.mode === 'edit') {
      updateMut.mutate(
        { eventId: dialogState.eventId, materialId: dialogState.item.id, payload },
        {
          onSuccess: () => {
            toast.success('Materi diperbarui.')
            setDialogState(null)
          },
          onError: (err) => setFormError(axiosErrorMessage(err)),
        },
      )
      return
    }
    createMut.mutate(
      { eventId: dialogState.eventId, payload },
      {
        onSuccess: () => {
          toast.success('Materi ditambahkan.')
          setDialogState(null)
        },
        onError: (err) => setFormError(axiosErrorMessage(err)),
      },
    )
  }

  const handleDelete = (item: EventMaterial) => {
    if (!window.confirm(`Hapus materi "${item.title}"?`)) return
    removeMut.mutate(
      { eventId: item.event_id, materialId: item.id },
      {
        onSuccess: () => toast.success('Materi dihapus.'),
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  const handleDownload = (item: EventMaterial) => {
    downloadFileMut.mutate(
      { eventId: item.event_id, materialId: item.id },
      {
        onSuccess: (blob) => downloadBlob(blob, item.original_name || 'materi.pdf'),
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  return (
    <div className="space-y-4">
      <Card>
        <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 sm:flex-row sm:items-center">
          <div className="space-y-1">
            <CardTitle className="text-base">Silabus seri</CardTitle>
            <CardDescription>
              Teks pengantar publik untuk seri ini. Maksimal 10.000 karakter.
            </CardDescription>
          </div>
          <Button
            size="sm"
            onClick={handleSaveSyllabus}
            disabled={updateSeriesMut.isPending || !syllabusDirty}
          >
            {updateSeriesMut.isPending ? 'Menyimpan...' : 'Simpan silabus'}
          </Button>
        </CardHeader>
        <CardContent className="space-y-2 p-5">
          <Label htmlFor="series-syllabus" className="sr-only">
            Silabus seri
          </Label>
          <Textarea
            id="series-syllabus"
            rows={5}
            maxLength={10000}
            value={syllabus}
            onChange={(e) => setSyllabus(e.target.value)}
            placeholder="Tulis pengantar materi, tujuan pembelajaran, atau ringkasan pokok bahasan seri kajian ini..."
          />
          <p className="text-right text-xs text-muted-foreground tabular-nums">
            {syllabus.length.toLocaleString('id-ID')} / 10.000 karakter
          </p>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 lg:flex-row lg:items-center">
          <div className="space-y-1">
            <CardTitle className="text-base">Materi per pertemuan</CardTitle>
            <CardDescription>
              Kelola PDF dan rekaman serta atur kebijakan akses (`Publik`, `Hadir`, `Susulan`).
            </CardDescription>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Select value={eventFilter} onValueChange={setEventFilter}>
              <SelectTrigger className="h-8 w-[150px] text-xs">
                <SelectValue placeholder="Pertemuan" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">Semua P</SelectItem>
                {groups.map((group, idx) => (
                  <SelectItem key={group.event_id} value={group.event_id}>
                    P{idx + 1} · {group.title}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select value={typeFilter} onValueChange={setTypeFilter}>
              <SelectTrigger className="h-8 w-[130px] text-xs">
                <SelectValue placeholder="Tipe" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">Semua tipe</SelectItem>
                <SelectItem value="pdf">PDF</SelectItem>
                <SelectItem value="recording">Rekaman</SelectItem>
              </SelectContent>
            </Select>
            <Select value={policyFilter} onValueChange={setPolicyFilter}>
              <SelectTrigger className="h-8 w-[150px] text-xs">
                <SelectValue placeholder="Kebijakan" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">Semua kebijakan</SelectItem>
                <SelectItem value="public">Publik</SelectItem>
                <SelectItem value="attended">Khusus hadir</SelectItem>
                <SelectItem value="catch_up">Bisa susulan</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </CardHeader>

        <CardContent className="space-y-4 p-5">
          {materialsQuery.isLoading ? (
            <p className="py-6 text-center text-sm text-muted-foreground">Memuat materi seri...</p>
          ) : null}
          {materialsQuery.isError ? (
            <p className="py-6 text-center text-sm text-destructive">
              {axiosErrorMessage(materialsQuery.error)}
            </p>
          ) : null}
          {!materialsQuery.isLoading && !materialsQuery.isError && groups.length === 0 ? (
            <p className="rounded-lg border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">
              Belum ada pertemuan terhubung di seri ini.
            </p>
          ) : null}

          {filteredGroups.map((group) => {
            const pIndex = groups.findIndex((g) => g.event_id === group.event_id) + 1
            return (
              <section key={group.event_id} className="space-y-2.5 rounded-lg border p-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex min-w-0 items-center gap-2">
                    <Badge variant="outline" className="tabular-nums">
                      P{pIndex}
                    </Badge>
                    <Link
                      to="/events/$eventId"
                      params={{ eventId: group.event_id }}
                      search={{ tab: 'content' }}
                      className="truncate text-sm font-semibold hover:underline"
                    >
                      {group.title}
                    </Link>
                  </div>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => {
                      setFormError('')
                      setDialogState({
                        mode: 'add',
                        eventId: group.event_id,
                        nextOrder: group.materials.length,
                      })
                    }}
                  >
                    <IconPlus className="mr-1 size-3.5" />
                    Tambah materi
                  </Button>
                </div>

                {group.filteredItems.length === 0 ? (
                  <p className="rounded-md border border-dashed px-3 py-4 text-center text-xs text-muted-foreground">
                    Belum ada materi
                    {typeFilter !== 'all' || policyFilter !== 'all' ? ' sesuai filter.' : '.'}
                  </p>
                ) : (
                  <div className="space-y-2">
                    {group.filteredItems.map((item) => {
                      const policy = item.access_policy ?? 'attended'
                      const policyMeta = getAccessPolicyMeta(policy)
                      return (
                        <div
                          key={item.id}
                          className="flex flex-wrap items-start justify-between gap-3 rounded-md border bg-muted/10 px-3 py-2.5"
                        >
                          <div className="min-w-0 flex-1 space-y-1">
                            <div className="flex flex-wrap items-center gap-2">
                              {item.material_type === 'pdf' ? (
                                <IconFileText className="size-4 shrink-0 text-teal-700" />
                              ) : (
                                <IconVideo className="size-4 shrink-0 text-teal-700" />
                              )}
                              <span className="text-sm font-medium wrap-anywhere">
                                {item.title}
                              </span>
                              <Badge variant="secondary" className="text-[11px]">
                                {MATERIAL_TYPE_LABEL[item.material_type]}
                              </Badge>
                              <Badge variant="outline" className={policyMeta.badgeClass}>
                                {policyMeta.shortLabel}
                              </Badge>
                            </div>
                            <p className="text-xs text-muted-foreground wrap-anywhere">
                              {item.has_file
                                ? `PDF lokal: ${item.original_name} (${formatFileSize(item.file_size)})`
                                : item.external_url}
                            </p>
                          </div>

                          <div className="flex shrink-0 items-center gap-1.5">
                            <Select
                              value={policy}
                              onValueChange={(value) =>
                                handleQuickPolicy(item, value as MaterialAccessPolicy)
                              }
                            >
                              <SelectTrigger className="h-8 w-[124px] text-xs">
                                <SelectValue />
                              </SelectTrigger>
                              <SelectContent>
                                <SelectItem value="attended">Hadir</SelectItem>
                                <SelectItem value="catch_up">Susulan</SelectItem>
                                <SelectItem value="public">Publik</SelectItem>
                              </SelectContent>
                            </Select>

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
                                  {item.has_file ? (
                                    <DropdownMenuItem onSelect={() => handleDownload(item)}>
                                      <IconDownload className="size-4" />
                                      Unduh PDF
                                    </DropdownMenuItem>
                                  ) : (
                                    <DropdownMenuItem asChild>
                                      <a
                                        href={item.external_url}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                      >
                                        <IconExternalLink className="size-4" />
                                        Buka tautan
                                      </a>
                                    </DropdownMenuItem>
                                  )}
                                  <DropdownMenuItem
                                    onSelect={() => {
                                      setFormError('')
                                      setDialogState({
                                        mode: 'edit',
                                        eventId: group.event_id,
                                        item,
                                        nextOrder: item.sort_order,
                                      })
                                    }}
                                  >
                                    <IconPencil className="size-4" />
                                    Ubah
                                  </DropdownMenuItem>
                                </DropdownMenuGroup>
                                <DropdownMenuSeparator />
                                <DropdownMenuGroup>
                                  <DropdownMenuItem
                                    variant="destructive"
                                    onSelect={() => handleDelete(item)}
                                  >
                                    <IconTrash className="size-4" />
                                    Hapus
                                  </DropdownMenuItem>
                                </DropdownMenuGroup>
                              </DropdownMenuContent>
                            </DropdownMenu>
                          </div>
                        </div>
                      )
                    })}
                  </div>
                )}
              </section>
            )
          })}
        </CardContent>
      </Card>

      {dialogState ? (
        <EventMaterialFormDialog
          key={dialogState.mode === 'edit' ? dialogState.item.id : `add-${dialogState.eventId}`}
          open
          editing={dialogState.mode === 'edit' ? dialogState.item : null}
          nextOrder={dialogState.nextOrder}
          busy={createMut.isPending || updateMut.isPending}
          errorMessage={formError}
          onClose={() => {
            setDialogState(null)
            setFormError('')
          }}
          onSubmit={handleDialogSubmit}
        />
      ) : null}
    </div>
  )
}
