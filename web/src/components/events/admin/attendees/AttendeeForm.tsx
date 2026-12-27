import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { Attendee, AttendeePayload } from '@/lib/api/models/attendee'

interface AttendeeFormProps {
  initial?: Attendee
  pending: boolean
  error: unknown
  submitLabel: string
  onCancel: () => void
  onSubmit: (payload: AttendeePayload) => void
}

export function AttendeeForm({
  initial,
  pending,
  error,
  submitLabel,
  onCancel,
  onSubmit,
}: AttendeeFormProps) {
  const form = useTextForm(
    {
      name: initial?.name ?? '',
      email: initial?.email ?? '',
      phone: initial?.phone ?? '',
    },
    (values) => {
      onSubmit({
        name: values.name.trim(),
        email: values.email.trim(),
        phone: values.phone.trim(),
      })
    },
  )

  return (
    <form
      onSubmit={form.onSubmit}
      className="grid gap-4 rounded-xl border bg-card p-4 [&_label]:grid [&_label]:gap-1.5 [&_label]:text-sm [&_label]:font-medium"
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <label>
          Nama lengkap
          <Input required maxLength={150} {...form.field('name')} placeholder="Ahmad Fulan" />
        </label>
        <label>
          Email
          <Input
            required
            type="email"
            maxLength={254}
            {...form.field('email')}
            placeholder="peserta@example.com"
          />
        </label>
      </div>
      <label>
        Nomor WhatsApp (opsional)
        <Input maxLength={32} {...form.field('phone')} placeholder="08123456789" />
      </label>
      {error ? (
        <p role="alert" className="text-sm text-destructive">
          {axiosErrorMessage(error)}
        </p>
      ) : null}
      <div className="flex flex-wrap justify-end gap-2">
        <Button type="button" variant="outline" disabled={pending} onClick={onCancel}>
          Batal
        </Button>
        <Button type="submit" disabled={pending}>
          {pending ? 'Menyimpan…' : submitLabel}
        </Button>
      </div>
    </form>
  )
}
