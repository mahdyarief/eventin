import { IconExternalLink } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import React, { useMemo, useState } from 'react'
import { toast } from 'sonner'

import type { Models } from '@/lib/api/models'
import type { AppColumnDef, BaseColumnProps } from '@/types/column'

import { toastAxiosError } from '@/lib/api/axios-error'
import { queries } from '@/lib/api/queries'
import { isSafeGoogleMapsUrl } from '@/lib/maps-url'

import CellItem from '../../common/cell-item'
import RowColumnAction from '../../common/row-column-action'
import SimpleAlertDialog from '../../common/simple-alert-dialog'
import { EditLocationForm } from './form'

type ColumnType = AppColumnDef<Models.Location>

const actionCell: ColumnType['cell'] = ({ row }) => <ActionCell record={row.original} />

export function LocationColumn({ loading }: BaseColumnProps) {
  const columns = useMemo<ColumnType[]>(
    () => [
      {
        accessorKey: 'name',
        header: 'Nama lokasi',
        cell: (info) => (
          <CellItem loading={loading}>
            <span className="font-medium">{info.getValue() as string}</span>
          </CellItem>
        ),
      },
      {
        accessorKey: 'default_gate',
        header: 'Gerbang bawaan',
        cell: (info) => (
          <CellItem loading={loading}>
            <span>{(info.getValue() as string) || '—'}</span>
          </CellItem>
        ),
      },
      {
        accessorKey: 'maps_url',
        header: 'Google Maps',
        cell: (info) => {
          const url = info.getValue() as string
          const safe = Boolean(url && isSafeGoogleMapsUrl(url))
          return (
            <CellItem loading={loading}>
              {safe ? (
                <a
                  href={url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center gap-1 text-sm font-medium text-primary underline-offset-4 hover:underline"
                >
                  <span>Buka peta</span>
                  <IconExternalLink className="size-3.5" aria-hidden />
                </a>
              ) : (
                <span className="text-muted-foreground">—</span>
              )}
            </CellItem>
          )
        },
      },
      {
        accessorKey: 'actions',
        header: 'Aksi',
        cell: actionCell,
        size: 160,
        minSize: 160,
      },
    ],
    [loading],
  )

  return columns
}

function ActionCell({ record }: { record: Models.Location }) {
  const [openEdit, setOpenEdit] = useState(false)
  const [openDelete, setOpenDelete] = useState(false)

  const deleteMutation = useMutation(queries.locations.delete())

  const handleDelete = async () => {
    try {
      await deleteMutation.mutateAsync(record.id)
      toast.success('Lokasi berhasil dihapus')
      setOpenDelete(false)
    } catch (error) {
      toastAxiosError(error as Error)
    }
  }

  return (
    <React.Fragment>
      <RowColumnAction onEdit={() => setOpenEdit(true)} onDelete={() => setOpenDelete(true)} />

      <SimpleAlertDialog
        title="Hapus lokasi ini?"
        description="Lokasi akan dihapus dari direktori. Teks lokasi pada acara yang sudah dibuat tetap tersimpan."
        open={openDelete}
        onOpenChange={setOpenDelete}
        onConfirm={handleDelete}
        confirmText="Hapus"
        variant="destructive"
      />

      <EditLocationForm open={openEdit} onOpenChange={setOpenEdit} record={record} />
    </React.Fragment>
  )
}
