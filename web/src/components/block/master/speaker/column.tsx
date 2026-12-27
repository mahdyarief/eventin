import { useMutation } from '@tanstack/react-query'
import React, { useMemo, useState } from 'react'
import { toast } from 'sonner'

import type { Models } from '@/lib/api/models'
import type { AppColumnDef, BaseColumnProps } from '@/types/column'

import { toastAxiosError } from '@/lib/api/axios-error'
import { queries } from '@/lib/api/queries'

import CellItem from '../../common/cell-item'
import RowColumnAction from '../../common/row-column-action'
import SimpleAlertDialog from '../../common/simple-alert-dialog'
import { EditSpeakerForm } from './form'

type ColumnType = AppColumnDef<Models.Speaker>

const actionCell: ColumnType['cell'] = ({ row }) => <ActionCell record={row.original} />

export function SpeakerColumn({ loading }: BaseColumnProps) {
  const columns = useMemo<ColumnType[]>(
    () => [
      {
        accessorKey: 'name',
        header: 'Nama',
        cell: (info) => (
          <CellItem loading={loading}>
            <span className="font-medium">{info.getValue() as string}</span>
          </CellItem>
        ),
      },
      {
        accessorKey: 'title',
        header: 'Gelar',
        cell: (info) => (
          <CellItem loading={loading}>
            <span>{(info.getValue() as string) || '—'}</span>
          </CellItem>
        ),
      },
      {
        accessorKey: 'bio',
        header: 'Profil singkat',
        cell: (info) => (
          <CellItem loading={loading}>
            <span className="line-clamp-1 max-w-xs text-muted-foreground">
              {(info.getValue() as string) || '—'}
            </span>
          </CellItem>
        ),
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

function ActionCell({ record }: { record: Models.Speaker }) {
  const [openEdit, setOpenEdit] = useState(false)
  const [openDelete, setOpenDelete] = useState(false)

  const deleteMutation = useMutation(queries.speakers.delete())

  const handleDelete = async () => {
    try {
      await deleteMutation.mutateAsync(record.id)
      toast.success('Pemateri berhasil dihapus')
      setOpenDelete(false)
    } catch (error) {
      toastAxiosError(error as Error)
    }
  }

  return (
    <React.Fragment>
      <RowColumnAction onEdit={() => setOpenEdit(true)} onDelete={() => setOpenDelete(true)} />

      <SimpleAlertDialog
        title="Hapus pemateri ini?"
        description="Pemateri akan dihapus dari direktori. Teks pemateri pada acara yang sudah dibuat tetap tersimpan."
        open={openDelete}
        onOpenChange={setOpenDelete}
        onConfirm={handleDelete}
        confirmText="Hapus"
        variant="destructive"
      />

      <EditSpeakerForm open={openEdit} onOpenChange={setOpenEdit} record={record} />
    </React.Fragment>
  )
}
