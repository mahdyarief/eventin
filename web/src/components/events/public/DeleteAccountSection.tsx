import { IconTrash } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { useState } from 'react'

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { memberQueries } from '@/lib/api/queries/member'
import { signOut } from '@/lib/auth/email-auth'

/** Self-service erasure (UU PDP): the user retypes the account email to confirm. */
export function DeleteAccountSection({ email }: { email: string }) {
  const [open, setOpen] = useState(false)
  const navigate = useNavigate()
  const deletion = useMutation(memberQueries.deleteAccount())
  const form = useTextForm({ confirm_email: '' }, ({ confirm_email }) =>
    deletion.mutate(confirm_email.trim(), {
      onSuccess: async () => {
        // The server already revoked every session; this clears the local tokens.
        await signOut()
        await navigate({ to: '/', replace: true })
      },
    }),
  )
  const matches = form.values.confirm_email.trim().toLowerCase() === email.toLowerCase()

  function onOpenChange(next: boolean) {
    if (deletion.isPending) return
    setOpen(next)
    form.reset()
    deletion.reset()
  }

  return (
    <section className="mt-12 rounded-2xl border border-destructive/30 bg-destructive-soft p-5 sm:p-7">
      <h2 className="text-xl font-extrabold tracking-tight">Hapus akun &amp; anonimisasi data</h2>
      <p className="mt-2 max-w-2xl text-sm text-muted-foreground">
        Nama, email, nomor WhatsApp dan jawaban formulir pada pendaftaran Anda diganti menjadi
        anonim, lalu akun ditutup. Catatan kehadiran tetap dihitung tanpa identitas Anda. Tindakan
        ini tidak dapat dibatalkan.{' '}
        <Link to="/privasi" className="font-bold text-primary underline underline-offset-4">
          Baca kebijakan privasi
        </Link>
      </p>
      <Button
        type="button"
        variant="destructive"
        className="mt-4 h-auto rounded-xl px-4 py-2.5 text-sm font-bold"
        onClick={() => setOpen(true)}
      >
        <IconTrash size={18} aria-hidden />
        Hapus akun saya
      </Button>
      <AlertDialog open={open} onOpenChange={onOpenChange}>
        <AlertDialogContent>
          <form onSubmit={form.onSubmit} className="grid gap-4">
            <AlertDialogHeader>
              <AlertDialogTitle>Hapus akun secara permanen?</AlertDialogTitle>
              <AlertDialogDescription>
                Ketik <strong className="wrap-anywhere">{email}</strong> untuk mengonfirmasi. Tiket
                aktif ikut tidak berlaku dan Anda keluar dari semua perangkat.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <div className="grid gap-2">
              <Label htmlFor="delete-account-email">Email akun</Label>
              <Input
                id="delete-account-email"
                type="email"
                autoComplete="off"
                required
                {...form.field('confirm_email')}
              />
            </div>
            {deletion.isError && (
              <p role="alert" className="text-sm text-destructive">
                {axiosErrorMessage(deletion.error)}
              </p>
            )}
            <AlertDialogFooter>
              <AlertDialogCancel type="button" disabled={deletion.isPending}>
                Batal
              </AlertDialogCancel>
              <Button type="submit" variant="destructive" disabled={!matches || deletion.isPending}>
                {deletion.isPending ? 'Menghapus…' : 'Hapus akun'}
              </Button>
            </AlertDialogFooter>
          </form>
        </AlertDialogContent>
      </AlertDialog>
    </section>
  )
}
