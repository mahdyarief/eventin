import type { Organizer } from '@/lib/api/queries/organizer'

import { SiteHeroSection } from './SiteHeroSection'
import { SiteImageField } from './SiteImageField'

export function SiteImagesSection({ current }: { current: Organizer }) {
  return (
    <>
      <section className="grid gap-4 rounded-2xl border bg-card p-5 shadow-xs md:p-6">
        <header>
          <h2 className="text-lg font-semibold">Logo dan ikon</h2>
          <p className="mt-1 text-sm text-muted-foreground">
            PNG atau JPG, maksimal 2 MB dan 3000 piksel per sisi, dengan sisi panjang maksimal 10
            kali sisi pendek. Gunakan gambar yang terbaca di latar terang. Perubahan langsung tampil
            ke pengunjung. Berkas disajikan apa adanya: bila berasal dari foto, hapus dulu data
            lokasinya (EXIF).
          </p>
        </header>
        <div className="grid gap-6 sm:grid-cols-2">
          <SiteImageField
            kind="logo"
            title="Logo"
            hint="Tampil di kepala situs, halaman masuk, panel admin, dan email, serta di pratinjau tautan bila gambar beranda tidak dipasang. Bila kosong, nama aplikasi yang tampil."
            url={current.logo_url}
          />
          <SiteImageField
            kind="icon"
            title="Ikon situs"
            hint="Tampil di tab browser dan layar utama ponsel setelah halaman dimuat ulang. Bila kosong, diturunkan dari logo."
            url={current.icon_url}
          />
        </div>
      </section>
      <SiteHeroSection current={current} />
    </>
  )
}
