import { useMutation } from '@tanstack/react-query'
import { toast } from 'sonner'

import type { Models } from '@/lib/api/models'
import type { BaseAbstractForm } from '@/types/form'

import SimpleAlertScrollableDialogForm from '@/components/block/common/simple-alert-scrollable-dialog-form'
import { useAppForm } from '@/hooks/form'
import { toastAxiosError } from '@/lib/api/axios-error'
import { SpeakerFormSchema, type SpeakerFormDto } from '@/lib/api/dtos/master/speaker/schema'
import { parseDto } from '@/lib/api/dtos/parse'
import { queries } from '@/lib/api/queries'

type AbstractFormProps = BaseAbstractForm<
  SpeakerFormDto,
  SpeakerFormDto,
  SpeakerFormDto,
  Models.Speaker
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
        toast.success(isEdit ? 'Pemateri diperbarui' : 'Pemateri ditambahkan')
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
      title={isEdit ? 'Ubah Pemateri' : 'Tambah Pemateri'}
      confirmText={isEdit ? 'Perbarui' : 'Simpan'}
      loading={mutation.isPending}
      size="md"
    >
      <div className="flex flex-col gap-4">
        <form.AppField
          name="name"
          children={(field) => (
            <field.TextField asterisk label="Nama lengkap" placeholder="mis. Ustadz Ahmad Fulan" />
          )}
        />
        <form.AppField
          name="title"
          children={(field) => (
            <field.TextField label="Gelar / panggilan" placeholder="mis. Lc., M.A." />
          )}
        />
        <form.AppField
          name="bio"
          children={(field) => (
            <field.TextField
              label="Profil singkat"
              placeholder="Bidang keilmuan atau asal instansi (opsional)"
            />
          )}
        />
      </div>
    </SimpleAlertScrollableDialogForm>
  )
}

interface AddSpeakerFormProps {
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function AddSpeakerForm({ open, onOpenChange }: AddSpeakerFormProps) {
  const mutation = useMutation(queries.speakers.create())

  return (
    <AbstractForm
      open={open}
      onOpenChange={onOpenChange}
      defaultValues={{ name: '', title: '', bio: '' }}
      schema={SpeakerFormSchema}
      mutation={mutation}
    />
  )
}

export function EditSpeakerForm({
  open,
  onOpenChange,
  record,
}: AddSpeakerFormProps & { record: Models.Speaker }) {
  const mutation = useMutation(queries.speakers.update(record.id))

  return (
    <AbstractForm
      open={open}
      onOpenChange={onOpenChange}
      defaultValues={{ name: record.name, title: record.title, bio: record.bio }}
      schema={SpeakerFormSchema}
      mutation={mutation}
      isEdit
    />
  )
}
