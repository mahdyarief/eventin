import { useMutation } from '@tanstack/react-query'
import { toast } from 'sonner'

import type { Models } from '@/lib/api/models'
import type { BaseAbstractForm } from '@/types/form'

import SimpleAlertScrollableDialogForm from '@/components/block/common/simple-alert-scrollable-dialog-form'
import { useAppForm } from '@/hooks/form'
import { toastAxiosError } from '@/lib/api/axios-error'
import { LocationFormSchema, type LocationFormDto } from '@/lib/api/dtos/master/location/schema'
import { parseDto } from '@/lib/api/dtos/parse'
import { queries } from '@/lib/api/queries'

type AbstractFormProps = BaseAbstractForm<
  LocationFormDto,
  LocationFormDto,
  LocationFormDto,
  Models.Location
> & {
  open: boolean
  onOpenChange: (open: boolean) => void
}

function AbstractForm({
  open,
  onOpenChange,
  defaultValues,
  schema,
  mutation,
  isEdit,
}: AbstractFormProps) {
  const form = useAppForm({
    defaultValues,
    validators: {
      onSubmit: schema,
      onChange: schema,
    },
    onSubmit: async ({ value }) => {
      try {
        await mutation.mutateAsync(parseDto(schema, value))
        toast.success(isEdit ? 'Lokasi diperbarui' : 'Lokasi ditambahkan')
        onOpenChange(false)
        form.reset()
      } catch (error) {
        toastAxiosError(error)
      }
    },
  })

  return (
    <SimpleAlertScrollableDialogForm
      onSubmit={(e) => {
        e.preventDefault()
        form.handleSubmit()
      }}
      open={open}
      onOpenChange={onOpenChange}
      title={isEdit ? 'Ubah Lokasi' : 'Tambah Lokasi'}
      confirmText={isEdit ? 'Perbarui' : 'Simpan'}
      loading={mutation.isPending}
      size="md"
    >
      <div className="flex flex-col gap-4">
        <form.AppField
          name="name"
          children={(field) => (
            <field.TextField asterisk label="Nama lokasi" placeholder="mis. Masjid Agung" />
          )}
        />
        <form.AppField
          name="address"
          children={(field) => (
            <field.TextField label="Alamat" placeholder="Jalan, kota, atau patokan (opsional)" />
          )}
        />
        <form.AppField
          name="default_gate"
          children={(field) => (
            <field.TextField label="Gerbang bawaan" placeholder="mis. Gerbang Utama (opsional)" />
          )}
        />
        <form.AppField
          name="maps_url"
          children={(field) => (
            <field.TextField label="Tautan Google Maps" placeholder="https://maps.app.goo.gl/..." />
          )}
        />
      </div>
    </SimpleAlertScrollableDialogForm>
  )
}

interface AddLocationFormProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function AddLocationForm({ open, onOpenChange }: AddLocationFormProps) {
  const mutation = useMutation(queries.locations.create())

  return (
    <AbstractForm
      open={open}
      onOpenChange={onOpenChange}
      defaultValues={{ name: '', address: '', default_gate: '', maps_url: '' }}
      schema={LocationFormSchema}
      mutation={mutation}
    />
  )
}

export function EditLocationForm({
  open,
  onOpenChange,
  record,
}: AddLocationFormProps & { record: Models.Location }) {
  const mutation = useMutation(queries.locations.update(record.id))

  return (
    <AbstractForm
      open={open}
      onOpenChange={onOpenChange}
      defaultValues={{
        name: record.name,
        address: record.address,
        default_gate: record.default_gate,
        maps_url: record.maps_url,
      }}
      schema={LocationFormSchema}
      mutation={mutation}
      isEdit
    />
  )
}
