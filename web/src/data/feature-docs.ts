/**
 * Katalog fitur untuk /system/docs. Status mengikuti kode: "Tersedia" punya UI web (default bila
 * status tidak ditulis), "Backend siap" baru punya API, "CI siap" baru punya pipeline build.
 */

export const FEATURE_STATUSES = ['Tersedia', 'Backend siap', 'CI siap'] as const
export type FeatureStatus = (typeof FEATURE_STATUSES)[number]

export type FeatureDoc = {
  title: string
  summary: string
  status: FeatureStatus
  location?: string
  /** Route tujuan lokasi; `external` dibuka di tab baru (halaman publik). */
  href?: string
  external?: boolean
  access: string
}

export type FeatureCategory = { id: string; title: string; features: FeatureDoc[] }
type CatalogEntry = Omit<FeatureDoc, 'status'> & { status?: FeatureStatus }

const EVENT_TAB = 'Acara saya › detail acara'

const CATALOG: { id: string; title: string; features: CatalogEntry[] }[] = [
  {
    id: 'acara',
    title: 'Acara & Storefront',
    features: [
      {
        title: 'Kelola acara',
        summary: 'Buat draf, edit, terbitkan, tutup pendaftaran, batalkan, arsipkan, hapus draf.',
        location: 'Acara saya (/dashboard)',
        href: '/dashboard',
        access: 'events.create / events.edit / events.publish',
      },
      {
        title: 'Poster, deskripsi berformat dan kustomisasi',
        summary: 'Unggah banner, editor teks berformat, tautan tambahan dan info pemegang tiket.',
        location: `${EVENT_TAB} › Konten › Edit acara`,
        href: '/dashboard',
        access: 'Pengelola acara',
      },
      {
        title: 'Duplikasi acara',
        summary: 'Salin acara beserta formulir dan sesi tanpa menyalin peserta atau tiket.',
        location: 'Acara saya › menu ••• kartu acara',
        href: '/dashboard',
        access: 'events.create',
      },
      {
        title: 'Rundown dan sesi',
        summary: 'Beberapa sesi dengan waktu, lokasi, pemateri dan kuota masing-masing.',
        location: `${EVENT_TAB} › Konten › Rundown`,
        href: '/dashboard',
        access: 'Pengelola acara',
      },
      {
        title: 'Formulir pendaftaran bersyarat',
        summary: 'Jenis input, pertanyaan wajib, kondisi kemunculan dan aturan kelayakan.',
        location: `${EVENT_TAB} › Konten › Formulir`,
        href: '/dashboard',
        access: 'Pengelola acara',
      },
      {
        title: 'Landing page dan storefront publik',
        summary: 'Agenda, pencarian acara, identitas penyelenggara dan tanggal Hijriah.',
        location: 'Halaman publik (/) dan /e/:slug',
        href: '/',
        external: true,
        access: 'Publik',
      },
      {
        title: 'Tema, SEO dan riwayat tampilan',
        summary:
          'Ubah draf tema/SEO lewat MCP, pratinjau bertoken 30 menit dan pulihkan revisi sebelumnya. ' +
          'Akun khusus storefront hanya dapat membuka Pengaturan bagian tampilan; ' +
          'riwayat butuh storefront.edit dan pemulihan juga butuh storefront.publish.',
        location: 'Pengaturan › Riwayat tampilan (/settings)',
        href: '/settings',
        access: 'storefront.edit (pulihkan: + storefront.publish)',
      },
      {
        title: 'SEO dan widget agenda',
        summary: 'Head SEO dari server, robots.txt, sitemap.xml dan widget agenda untuk situs.',
        location: '/embed/agenda, /sitemap.xml',
        href: '/embed/agenda',
        external: true,
        access: 'Publik',
      },
    ],
  },
  {
    id: 'pendaftaran',
    title: 'Pendaftaran & Keluarga',
    features: [
      {
        title: 'Pendaftaran tamu dan tiket QR',
        summary: 'Daftar tanpa akun, QR unik, unduh PNG/PDF; kuota terakhir aman saat serentak.',
        location: '/e/:slug',
        access: 'Publik',
      },
      {
        title: 'Registrasi keluarga dan kuota per area',
        summary: 'Satu kontak, beberapa tiket bernama; kuota per sesi dan area ikhwan/akhwat.',
        location: '/e/:slug',
        access: 'Publik',
      },
      {
        title: 'RSVP, pembatalan mandiri dan penggantian QR',
        summary: 'Jamaah konfirmasi hadir, batal mandiri atau ganti QR tanpa mengurangi kuota.',
        location: '/e/:slug dan /member',
        href: '/member',
        external: true,
        access: 'Pemegang tiket',
      },
      {
        title: 'Daftar tunggu otomatis',
        summary: 'Antrean saat penuh; tempat kosong ditawarkan berurutan dengan batas waktu klaim.',
        location: `${EVENT_TAB} › Peserta › Antrean`,
        href: '/dashboard',
        access: 'attendees.manage',
      },
      {
        title: 'Undangan privat dan persetujuan',
        summary: 'Tautan unik, kode undangan dan persetujuan registrasi oleh admin.',
        location: `${EVENT_TAB} › Peserta › Undangan`,
        href: '/dashboard',
        access: 'attendees.manage',
      },
      {
        title: 'Manajemen peserta',
        summary: 'Cari, filter, tambah, edit, cabut, kirim ulang, aksi massal, impor CSV/Excel.',
        location: `${EVENT_TAB} › Peserta`,
        href: '/dashboard',
        access: 'attendees.view / attendees.manage',
      },
      {
        title: 'Transfer dan pemulihan tiket',
        summary: 'Pindahkan tiket ke pemegang lain atau pulihkan tiket yang dicabut.',
        status: 'Backend siap',
        access: 'Pemegang tiket / attendees.manage',
      },
    ],
  },
  {
    id: 'checkin',
    title: 'Check-in & Offline',
    features: [
      {
        title: 'Pemindai QR dan kode manual',
        summary: 'Kamera HP atau kode manual dengan hasil jelas; scan ganda dicegah di server.',
        location: `${EVENT_TAB} › Check-in`,
        href: '/dashboard',
        access: 'checkin.scan / petugas acara',
      },
      {
        title: 'Cari peserta, kios dan pemindai USB/Bluetooth',
        summary: 'Check-in lewat nama atau nomor HP, mode kios dan pemindai keyboard-wedge.',
        location: `${EVENT_TAB} › Check-in`,
        href: '/dashboard',
        access: 'checkin.scan',
      },
      {
        title: 'Koreksi, check-out dan riwayat scan',
        summary: 'Koreksi dengan catatan audit, check-out, masuk kembali dan log per petugas.',
        location: `${EVENT_TAB} › Check-in / Peserta`,
        href: '/dashboard',
        access: 'checkin.override',
      },
      {
        title: 'Monitor kehadiran langsung',
        summary: 'Statistik kehadiran per sesi, gerbang dan petugas yang diperbarui berkala.',
        location: `${EVENT_TAB} › Ringkasan`,
        href: '/dashboard',
        access: 'reports.view / pengelola acara',
      },
      {
        title: 'Antrean check-in offline',
        summary: 'Manifest offline dan antrean IndexedDB; sinkron otomatis dengan penanda konflik.',
        location: `${EVENT_TAB} › Check-in`,
        href: '/dashboard',
        access: 'checkin.scan',
      },
      {
        title: 'QR TOTP bergulir dan tautan check-in publik',
        summary: 'QR yang berganti tiap periode dan tautan bertoken untuk petugas tanpa akun.',
        status: 'Backend siap',
        access: 'Pengelola acara',
      },
    ],
  },
  {
    id: 'kajian',
    title: 'Kajian Berseri & Sertifikat',
    features: [
      {
        title: 'Kajian berseri',
        summary: 'Hubungkan pertemuan, silabus, matriks kehadiran dan jadwal berulang.',
        location: 'Kajian berseri (/series)',
        href: '/series',
        access: 'series.manage',
      },
      {
        title: 'Sertifikat kehadiran',
        summary: 'Terbit otomatis sesuai ambang persentase kehadiran; unduh PDF.',
        location: 'Kajian berseri › detail',
        href: '/series',
        access: 'series.cert_issue',
      },
      {
        title: 'Materi kajian',
        summary: 'PDF atau rekaman yang hanya dibuka jamaah yang memenuhi kebijakan akses.',
        location: `${EVENT_TAB} › Konten › Materi`,
        href: '/dashboard',
        access: 'materials.policy',
      },
      {
        title: 'Konsumsi dan QR penukaran',
        summary: 'Rekap kebutuhan per orang dan penukaran jatah tanpa mengubah check-in.',
        location: `${EVENT_TAB} › Konten › Konsumsi`,
        href: '/dashboard',
        access: 'Pengelola acara / petugas',
      },
      {
        title: 'Panitia, relawan dan jadwal tugas',
        summary: 'Tugaskan panitia per gerbang, kelola relawan dan giliran tugas.',
        location: `${EVENT_TAB} › Tim`,
        href: '/dashboard',
        access: 'events.staff',
      },
    ],
  },
  {
    id: 'komunikasi',
    title: 'Komunikasi & Pengingat',
    features: [
      {
        title: 'Templat WhatsApp dan email',
        summary: 'Templat default atau per acara; email HTML lewat antrean dengan retry.',
        location: 'Pengaturan dan detail acara › Tim',
        href: '/settings',
        access: 'comms.templates',
      },
      {
        title: 'Pengingat dan pengumuman',
        summary: 'Pengingat H-1 dan menjelang acara sesuai zona waktu, pengumuman perubahan.',
        location: `${EVENT_TAB} › Tim › Email`,
        href: '/dashboard',
        access: 'comms.send',
      },
      {
        title: 'Riwayat pengiriman',
        summary: 'Status, alasan kegagalan dan kirim ulang pesan yang gagal.',
        location: 'Riwayat pengiriman (/email-history)',
        href: '/email-history',
        access: 'reports.view',
      },
    ],
  },
  {
    id: 'laporan',
    title: 'Laporan & Data',
    features: [
      {
        title: 'Laporan acara',
        summary: 'Registrasi harian, kedatangan per jam, % hadir, jamaah baru dan konversi.',
        location: `${EVENT_TAB} › Ringkasan`,
        href: '/dashboard',
        access: 'reports.view',
      },
      {
        title: 'Ekspor dan dokumen massal',
        summary: 'CSV, XLSX, PDF tiket, ZIP QR dan tanda nama peserta.',
        location: `${EVENT_TAB} › Ringkasan`,
        href: '/dashboard',
        access: 'attendees.export',
      },
      {
        title: 'Direktori jamaah',
        summary: 'Daftar jamaah lintas acara beserta riwayat kehadiran.',
        location: 'Direktori jamaah (/attendees)',
        href: '/attendees',
        access: 'attendees.view',
      },
    ],
  },
  {
    id: 'master',
    title: 'Master Data',
    features: [
      {
        title: 'Kategori',
        summary: 'Kelompokkan acara untuk agenda dan pencarian.',
        location: 'Kategori (/master/categories)',
        href: '/master/categories',
        access: 'master.manage',
      },
      {
        title: 'Pemateri',
        summary: 'Direktori ustaz dan pemateri yang dipakai ulang di acara.',
        location: 'Pemateri (/master/speakers)',
        href: '/master/speakers',
        access: 'master.manage',
      },
      {
        title: 'Lokasi',
        summary: 'Lokasi dengan area dan tautan Google Maps.',
        location: 'Lokasi (/master/locations)',
        href: '/master/locations',
        access: 'master.manage',
      },
    ],
  },
  {
    id: 'akses',
    title: 'Pengguna & Hak Akses',
    features: [
      {
        title: 'Peran dan izin (RBAC)',
        summary: 'Peran sistem dan kustom dengan katalog izin; berlaku paling lambat 30 detik.',
        location: 'Pengguna & Hak Akses › Peran',
        href: '/system/access',
        access: 'roles.manage',
      },
      {
        title: 'Kelola pengguna',
        summary: 'Tambah pengguna, ubah peran, nonaktifkan akun dengan pencegahan eskalasi.',
        location: 'Pengguna & Hak Akses › Pengguna',
        href: '/system/access',
        access: 'users.view / users.manage',
      },
      {
        title: 'Log audit akses',
        summary: 'Jejak perubahan pengguna, peran dan izin.',
        location: 'Pengguna & Hak Akses › Log Audit',
        href: '/system/access',
        access: 'audit.view',
      },
      {
        title: 'Portal member dan login',
        summary: 'Tiket dan riwayat di /member; login email atau Google (perlu OAuth).',
        location: '/member, /sign-in, /admin',
        href: '/member',
        external: true,
        access: 'Member terverifikasi',
      },
    ],
  },
  {
    id: 'privasi',
    title: 'Privasi & Legal',
    features: [
      {
        title: 'Hapus akun mandiri',
        summary: 'Member menghapus akunnya sendiri dari portal.',
        location: '/member',
        href: '/member',
        external: true,
        access: 'Member',
      },
      {
        title: 'Kebijakan privasi dan ketentuan',
        summary: 'Halaman kebijakan privasi dan syarat penggunaan.',
        location: '/privasi, /ketentuan',
        href: '/privasi',
        external: true,
        access: 'Publik',
      },
    ],
  },
  {
    id: 'integrasi',
    title: 'Integrasi & Mobile',
    features: [
      {
        title: 'Identitas penyelenggara',
        summary: 'Nama aplikasi, nama penyelenggara, kontak dan tampilan landing page.',
        location: 'Pengaturan (/settings)',
        href: '/settings',
        access: 'settings.manage',
      },
      {
        title: 'Kunci API dan webhook',
        summary:
          'Buat dan cabut kunci API (irisan scope kunci dan izin pembuat) di Pengaturan. ' +
          'Webhook baru dapat dikelola; pengiriman event belum aktif.',
        location: 'Pengaturan › Kunci API (/settings)',
        href: '/settings',
        access: 'settings.manage',
      },
      {
        title: 'Endpoint MCP (acara & storefront)',
        summary:
          'Streamable HTTP di /mcp dengan header X-API-Key (22 tool: info, identitas, baca/buat/ubah acara dan posternya, ' +
          'tema, SEO, pratinjau, terbit, rollback, ekspor/impor). Pembatas laju di memori per replika.',
        status: 'Backend siap',
        location: '/mcp (header X-API-Key)',
        access:
          'Kunci API (events.view, events.edit, events.edit_published, storefront.edit, storefront.publish)',
      },
      {
        title: 'APK Android (Tauri)',
        summary: 'Workflow Android APK di GitHub Actions, dijalankan manual.',
        status: 'CI siap',
        access: 'Pengembang',
      },
    ],
  },
]

export const FEATURE_CATEGORIES: FeatureCategory[] = CATALOG.map((category) => ({
  ...category,
  features: category.features.map((feature) => ({ status: 'Tersedia', ...feature })),
}))
