import { useMutation, useQuery } from '@tanstack/react-query'
import { createFileRoute, Link } from '@tanstack/react-router'
import { CheckCircle2, Contact, Ticket } from 'lucide-react'
import { useState, type FormEvent } from 'react'

import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { queries } from '@/lib/api/queries'
import { organizerQueries, type Organizer } from '@/lib/api/queries/organizer'
import { ROLES } from '@/lib/constants/auth'

export const Route = createFileRoute('/(app)/settings/')({ component: Settings })

function Settings() {
  const profile = useQuery(queries.auth.profile())
  const allowed = profile.data?.data.role === ROLES.SUPER_USER
  const organizer = useQuery({ ...organizerQueries.detail, enabled: allowed })
  if (profile.isError || (allowed && organizer.isError && !organizer.data)) {
    const failed = profile.isError ? profile : organizer
    return (
      <div role="alert" className="grid justify-items-start gap-3 p-5">
        <p>Gagal memuat {profile.isError ? 'profil akun' : 'pengaturan penyelenggara'}.</p>
        <Button
          variant="outline"
          disabled={failed.isFetching}
          onClick={() => void failed.refetch()}
        >
          Coba lagi
        </Button>
      </div>
    )
  }
  if (profile.isPending || (allowed && !organizer.data))
    return (
      <p role="status" className="p-5">
        {profile.isPaused || organizer.isPaused
          ? 'Menunggu koneksi internet…'
          : 'Memuat pengaturan…'}
      </p>
    )
  if (!allowed || !organizer.data)
    return (
      <div className="grid justify-items-start gap-3 p-5">
        <p role="alert">Hanya administrator utama yang dapat mengubah pengaturan penyelenggara.</p>
        <Link className="underline" to="/dashboard">
          Kembali ke acara saya
        </Link>
      </div>
    )
  return (
    <main className="mx-auto grid w-full min-w-0 max-w-5xl gap-6 py-3 md:px-5 md:py-6">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Pengaturan</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          Identitas penyelenggara ini berlaku untuk seluruh acara.
        </p>
      </header>
      {organizer.isRefetchError && (
        <p role="alert">Gagal memperbarui tampilan. Data terakhir masih ditampilkan.</p>
      )}
      <OrganizerForm current={organizer.data} />
    </main>
  )
}

function OrganizerForm({ current }: { current: Organizer }) {
  const [draft, setDraft] = useState<Organizer | null>(null)
  const form = draft ?? current
  const save = useMutation(organizerQueries.save)
  function change(key: keyof Organizer, value: string) {
    if (!save.isIdle) save.reset()
    setDraft({ ...form, [key]: value })
  }
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (save.isPending) return
    save.mutate(
      {
        app_name: form.app_name.trim(),
        name: form.name.trim(),
        description: form.description.trim(),
        contact: form.contact.trim(),
      },
      { onSuccess: () => setDraft(null) },
    )
  }
  return (
    <div className="grid min-w-0 items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <form onSubmit={submit} className="min-w-0 rounded-2xl border bg-card p-5 shadow-xs md:p-6">
        <fieldset
          className="grid min-w-0 gap-5 [&_label]:grid [&_label]:gap-2 [&_label]:text-sm [&_label]:font-medium"
          disabled={save.isPending}
        >
          <label>
            Nama aplikasi
            <Input
              required
              maxLength={60}
              pattern=".*\S.*"
              title="Masukkan nama aplikasi."
              value={form.app_name}
              onChange={(e) => change('app_name', e.target.value)}
            />
          </label>
          <label>
            Nama penyelenggara
            <Input
              required
              maxLength={120}
              pattern=".*\S.*"
              title="Masukkan nama penyelenggara."
              value={form.name}
              onChange={(e) => change('name', e.target.value)}
              placeholder="Nama masjid atau komunitas"
            />
          </label>
          <label>
            Deskripsi (opsional)
            <Textarea
              maxLength={500}
              rows={4}
              value={form.description}
              onChange={(e) => change('description', e.target.value)}
            />
            <span className="text-right text-xs font-normal text-muted-foreground">
              {form.description.length}/500
            </span>
          </label>
          <label>
            Kontak publik (opsional)
            <Input
              maxLength={250}
              value={form.contact}
              onChange={(e) => change('contact', e.target.value)}
              placeholder="Email, telepon, tautan, atau keterangan"
            />
          </label>
          <div className="flex flex-wrap gap-3 border-t pt-5">
            <Button type="submit">{save.isPending ? 'Menyimpan…' : 'Simpan perubahan'}</Button>
            {draft && (
              <Button
                variant="outline"
                type="button"
                onClick={() => {
                  save.reset()
                  setDraft(null)
                }}
              >
                Batalkan
              </Button>
            )}
          </div>
        </fieldset>
        {save.isSuccess && (
          <p
            role="status"
            className="mt-4 flex items-center gap-2 text-sm text-teal-800 dark:text-teal-300"
          >
            <CheckCircle2 size={17} />
            Pengaturan berhasil disimpan.
          </p>
        )}
        {save.isPaused && (
          <p role="status" className="mt-4 text-sm">
            Menunggu koneksi untuk menyimpan perubahan…
          </p>
        )}
        {save.isError && (
          <p role="alert" className="mt-4 text-sm text-destructive">
            Gagal menyimpan pengaturan. {axiosErrorMessage(save.error)}
          </p>
        )}
      </form>
      <aside className="min-w-0">
        <h2 className="mb-3 text-sm font-semibold">Pratinjau</h2>
        <div className="overflow-hidden rounded-2xl border bg-card wrap-anywhere">
          <div className="flex items-center gap-3 bg-teal-950 p-5 text-lg font-semibold text-white">
            <Ticket className="size-6 shrink-0" />
            {form.app_name.trim() || 'Nama aplikasi'}
          </div>
          <div className="grid gap-3 p-5">
            <h3 className="text-xl font-semibold">{form.name.trim() || 'Nama penyelenggara'}</h3>
            {form.description.trim() && (
              <p className="text-sm leading-relaxed whitespace-pre-wrap text-muted-foreground">
                {form.description}
              </p>
            )}
            {form.contact.trim() && (
              <p className="flex items-start gap-2 border-t pt-4 text-sm">
                <Contact className="size-5 shrink-0" />
                {form.contact}
              </p>
            )}
          </div>
        </div>
      </aside>
    </div>
  )
}
