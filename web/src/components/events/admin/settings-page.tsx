import { useMutation, useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { CheckCircle2, Contact, Ticket } from 'lucide-react'

import { EmailQueuePanel } from '@/components/events/admin/EmailQueuePanel'
import { DefaultEmailTemplateEditor } from '@/components/events/admin/EmailTemplateEditor'
import { SiteImagesSection } from '@/components/events/admin/SiteImagesSection'
import { DefaultWhatsAppTemplateEditor } from '@/components/events/admin/WhatsAppTemplateEditor'
import { APIKeysSection } from '@/components/integrations/api-keys-section'
import { RevisionHistory } from '@/components/storefront-admin/revision-history'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { queries } from '@/lib/api/queries'
import { organizerQueries, type Organizer } from '@/lib/api/queries/organizer'
import { settingsSectionsFor } from '@/lib/permissions'

export function Settings() {
  const profile = useQuery(queries.auth.profile())
  const sections = settingsSectionsFor(profile.data?.data)
  const canManageSettings = sections.manageSettings
  const canEditStorefront = sections.storefrontEdit
  const canPublishStorefront = sections.storefrontPublish
  // The server lets either permission change the site identity.
  const canEditImages = canManageSettings || canPublishStorefront
  const organizer = useQuery({ ...organizerQueries.detail, enabled: canEditImages })
  if (profile.isError || (canEditImages && organizer.isError && !organizer.data)) {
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
  if (profile.isPending || (canEditImages && !organizer.data))
    return (
      <p role="status" className="p-5">
        {profile.isPaused || organizer.isPaused
          ? 'Menunggu koneksi internet…'
          : 'Memuat pengaturan…'}
      </p>
    )
  if (!canManageSettings && !canEditStorefront && !canPublishStorefront)
    return (
      <div className="grid justify-items-start gap-3 p-5">
        <p role="alert">Hanya administrator utama yang dapat mengubah pengaturan penyelenggara.</p>
        <Link className="underline" to="/dashboard">
          Kembali ke acara saya
        </Link>
      </div>
    )
  if (!canManageSettings && !canEditStorefront && canPublishStorefront)
    return (
      <div className="mx-auto grid w-full min-w-0 max-w-5xl gap-6 py-3 md:px-5 md:py-6">
        <header>
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Pengaturan</h1>
          <p className="mt-2 text-sm text-muted-foreground">
            Riwayat perubahan tampilan halaman publik.
          </p>
        </header>
        <p role="alert" className="rounded-xl border p-4 text-sm text-muted-foreground">
          Akun ini memiliki izin menerbitkan tampilan, tetapi belum memiliki izin melihat riwayat
          tampilan (storefront.edit).
        </p>
        {organizer.data && <SiteImagesSection current={organizer.data} />}
      </div>
    )
  return (
    <div className="mx-auto grid w-full min-w-0 max-w-5xl gap-6 py-3 md:px-5 md:py-6">
      <header>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Pengaturan</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          {canManageSettings
            ? 'Identitas penyelenggara ini berlaku untuk seluruh acara.'
            : 'Riwayat perubahan tampilan halaman publik.'}
        </p>
      </header>
      {canManageSettings && organizer.data && (
        <>
          {organizer.isRefetchError && (
            <p role="alert">Gagal memperbarui tampilan. Data terakhir masih ditampilkan.</p>
          )}
          <OrganizerForm current={organizer.data} />
          <SiteImagesSection current={organizer.data} />
          <section className="grid gap-4 rounded-2xl border bg-card p-5 shadow-xs md:p-6">
            <header>
              <h2 className="text-lg font-semibold">Templat WhatsApp Default</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Digunakan saat membagikan tiket melalui WhatsApp jika acara belum memiliki templat
                khusus.
              </p>
            </header>
            <DefaultWhatsAppTemplateEditor />
          </section>
          <section className="grid gap-4 rounded-2xl border bg-card p-5 shadow-xs md:p-6">
            <header>
              <h2 className="text-lg font-semibold">Templat Email HTML Default</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Menggunakan identitas penyelenggara dengan sanitasi HTML otomatis terhadap XSS dan
                injeksi header.
              </p>
            </header>
            <DefaultEmailTemplateEditor />
          </section>
          <section className="grid gap-4 rounded-2xl border bg-card p-5 shadow-xs md:p-6">
            <header>
              <h2 className="text-lg font-semibold">Antrean Pengiriman Email</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Pantau status pengiriman email latar belakang dan coba ulang email gagal tanpa
                membuat tiket baru.
              </p>
            </header>
            <EmailQueuePanel />
          </section>
          <section className="grid min-w-0 gap-4 rounded-2xl border bg-card p-5 shadow-xs md:p-6">
            <header>
              <h2 className="text-lg font-semibold">Kunci API</h2>
              <p className="mt-1 text-sm text-muted-foreground">
                Buat dan cabut kunci untuk menghubungkan agent AI atau integrasi eksternal ke server
                MCP.
              </p>
            </header>
            <APIKeysSection />
          </section>
        </>
      )}
      {!canManageSettings && canPublishStorefront && organizer.data && (
        <SiteImagesSection current={organizer.data} />
      )}
      {canEditStorefront && (
        <section className="grid min-w-0 gap-4 rounded-2xl border bg-card p-5 shadow-xs md:p-6">
          <header>
            <h2 className="text-lg font-semibold">Riwayat tampilan</h2>
            <p className="mt-1 text-sm text-muted-foreground">
              Lihat siapa mengubah tampilan halaman publik dan pulihkan revisi sebelumnya bila
              diperlukan.
            </p>
          </header>
          <RevisionHistory canPublish={canPublishStorefront} />
        </section>
      )}
    </div>
  )
}

/** The fields of this form; the images are saved by their own sections. */
function organizerText({ app_name, name, description, contact }: Organizer) {
  return { app_name, name, description, contact }
}

function OrganizerForm({ current }: { current: Organizer }) {
  const save = useMutation(organizerQueries.save)
  const editor = useTextForm(organizerText(current), (values) => {
    if (save.isPending) return
    save.mutate(
      {
        app_name: values.app_name.trim(),
        name: values.name.trim(),
        description: values.description.trim(),
        contact: values.contact.trim(),
      },
      { onSuccess: (profile) => editor.reset(organizerText(profile)) },
    )
  })
  const form = editor.values
  return (
    <div className="grid min-w-0 items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
      <form
        onSubmit={editor.onSubmit}
        onChange={() => {
          if (!save.isIdle) save.reset()
        }}
        className="min-w-0 rounded-2xl border bg-card p-5 shadow-xs md:p-6"
      >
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
              {...editor.field('app_name')}
            />
          </label>
          <label>
            Nama penyelenggara
            <Input
              required
              maxLength={120}
              pattern=".*\S.*"
              title="Masukkan nama penyelenggara."
              {...editor.field('name')}
              placeholder="Nama masjid atau komunitas"
            />
          </label>
          <label>
            Deskripsi (opsional)
            <Textarea maxLength={500} rows={4} {...editor.field('description')} />
            <span className="text-right text-xs font-normal text-muted-foreground">
              {form.description.length}/500
            </span>
          </label>
          <label>
            Kontak publik (opsional)
            <Input
              maxLength={250}
              {...editor.field('contact')}
              placeholder="Email, telepon, tautan, atau keterangan"
            />
          </label>
          <div className="flex flex-wrap gap-3 border-t pt-5">
            <Button type="submit">{save.isPending ? 'Menyimpan…' : 'Simpan perubahan'}</Button>
            {editor.isDirty && (
              <Button
                variant="outline"
                type="button"
                onClick={() => {
                  save.reset()
                  editor.reset(organizerText(current))
                }}
              >
                Batalkan
              </Button>
            )}
          </div>
        </fieldset>
        {save.isSuccess && (
          <p role="status" className="mt-4 flex items-center gap-2 text-sm text-success">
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
          <div className="light-scope flex items-center gap-3 bg-primary-deep p-5 text-lg font-semibold text-primary-foreground">
            {current.logo_url ? (
              <img
                src={current.logo_url}
                alt=""
                className="h-9 max-w-32 shrink-0 rounded-md bg-card object-contain p-1"
              />
            ) : (
              <Ticket className="size-6 shrink-0" />
            )}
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
