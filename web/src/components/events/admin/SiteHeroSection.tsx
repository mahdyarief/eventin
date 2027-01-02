import { useMutation } from '@tanstack/react-query'
import { toast } from 'sonner'

import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { organizerQueries, type Organizer } from '@/lib/api/queries/organizer'
import { DEFAULT_HERO } from '@/lib/hero-image'

import { SiteImageField } from './SiteImageField'

export function SiteHeroSection({ current }: { current: Organizer }) {
  const visibility = useMutation(organizerQueries.setHeroHidden)

  function handleVisible(visible: boolean) {
    visibility.mutate(!visible, {
      onSuccess: () => toast.success(visible ? 'Gambar ditampilkan' : 'Gambar disembunyikan'),
    })
  }

  return (
    <section className="grid gap-4 rounded-2xl border bg-card p-5 shadow-xs md:p-6">
      <header>
        <h2 className="text-lg font-semibold">Gambar beranda</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Tampil di beranda, halaman masuk, acara tanpa banner, dan pratinjau tautan yang dibagikan.
          PNG atau JPG, maksimal 2 MB, 400–3000 piksel per sisi, dengan sisi panjang maksimal 4 kali
          sisi pendek. Data lokasi foto (EXIF) dihapus saat diunggah. Judul dan teks beranda
          mengikuti nama penyelenggara dan deskripsi.
        </p>
      </header>
      <div className="flex items-center gap-3">
        <Switch
          id="hero-visible"
          checked={!current.hero_hidden}
          disabled={visibility.isPending}
          onCheckedChange={handleVisible}
        />
        <Label htmlFor="hero-visible">Tampilkan gambar</Label>
      </div>
      {visibility.error && (
        <p role="alert" className="text-xs text-destructive">
          {axiosErrorMessage(visibility.error)}
        </p>
      )}
      <SiteImageField
        kind="hero"
        title="Gambar"
        hint="Bagian tepi dapat terpotong mengikuti ukuran layar. Bila kosong, ilustrasi bawaan yang tampil."
        url={current.hero_url}
        fallbackUrl={DEFAULT_HERO}
      />
    </section>
  )
}
