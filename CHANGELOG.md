# Changelog

Semua perubahan penting pada **Eventin** dicatat dalam berkas ini.
Format mengacu pada [Keep a Changelog](https://keepachangelog.com/id-ID/1.1.0/).

## [Unreleased]

### Ditambahkan
- **Acara lewat agent AI (migrasi `000042_events_edit_published`)**: empat tool MCP baru, `create_event`, `update_event`, `upload_event_image`, dan `delete_event_image` (kini 22 tool). Kunci API dapat membawa `events.edit` untuk membuat dan mengubah draf, ditambah hak baru `events.edit_published` untuk acara yang sudah terbit. Kunci tidak dapat menerbitkan, menarik, membatalkan, mengarsipkan, atau menghapus acara. Peran yang punya `events.edit` mendapat hak baru itu; kunci lama tidak. Perubahan lewat kunci tercatat di log audit dengan nama kuncinya.
- `get_event` kini mengembalikan semua isian yang dapat diubah, ditambah `version` dan `banner_url`.
- **Tombol daftar di dekat judul acara pada layar sempit.** Di bawah 1024px, formulir pendaftaran berada di bawah poster dan deskripsi. Tombol di bawah judul kini langsung membawa pengunjung ke sana. Teksnya mengikuti teks tombol acara, atau "Masuk daftar tunggu" bila kuota penuh. Tombol tidak tampil bila pendaftaran belum dibuka, sudah ditutup, atau dibatalkan, dan bila panel sedang menampilkan tiket. Tampilan desktop tidak berubah.

### Diperbaiki
- **Tanggal acara dibatasi tahun 2000–2100 (UTC)** di panel, REST, dan MCP: waktu mulai, buka dan tutup pendaftaran, sesi, giliran relawan, duplikat, dan jadwal berulang. Sebelumnya tanggal yang dalam UTC jatuh di tahun 10000 tersimpan, lalu membuat daftar acara menjawab 500.
- Kuota area dan kapasitas sesi di atas 2.147.483.647, serta UUID nol pada `speaker_id` dan `location_id`, kini dijawab 400, bukan 500.
- Jawaban idempotensi tidak lagi dipakai bersama oleh kunci API berbeda milik pembuat yang sama.

## [1.2.0] — 2027-01-02

### Diubah
- **Poster acara tampil utuh di halaman acara.** Gambar dari "Poster atau banner" kini berada di bawah judul tanpa dipotong atau digelapkan, dan dapat ditekan untuk diperbesar. Judul acara berada di panel warna situs, tidak lagi menimpa gambar. Gambar yang sudah diunggah langsung mengikuti tampilan ini. Acara tanpa gambar tidak berubah. Pratinjau di formulir acara juga menampilkan gambar secara utuh.

## [1.1.0] — 2027-01-02

### Perhatian sebelum memperbarui
- **Pengaturan SMTP bawaan Authula tidak lagi berlaku.** Email akun selalu dikirim lewat Resend dengan `RESEND_API_KEY` dan `FROM_ADDRESS`. Instalasi yang mengisi `EMAIL_PROVIDER`, `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, atau `SMTP_PASS` harus menyiapkan Resend sebelum memperbarui. Server mencatat peringatan saat mulai bila salah satunya terisi. Variabel itu tidak pernah didokumentasikan di sini, dan berkas Compose bawaan tidak meneruskannya.

### Ditambahkan
- **Logo dan ikon situs (migrasi `000040_organizer_images`)**: unggah dan hapus lewat **Pengaturan › Logo dan ikon**, `POST`/`DELETE /api/v1/organizer/logo` dan `/icon`, atau tool MCP `upload_site_image` dan `delete_site_image` (kini 17 tool). Logo tampil di kepala situs, halaman masuk, dan panel admin. Ikon tab, `apple-touch-icon`, dan `/site.webmanifest` memakai ikon, atau turunan logo bila ikon kosong. Tanpa logo dan ikon, HTML publik tidak berubah.
- Unggahan logo dan ikon hanya menerima PNG dan JPG (maksimal 2 MB, sisi 32–3000 piksel, rasio maksimal 10:1) setelah isi berkas didekode. SVG dan WebP ditolak. Server mendekode satu gambar pada satu waktu dan menolak JPG progresif yang pemindaiannya berlebihan.
- **Logo di email**: email tiket, pengingat, pengumuman, dan akun menampilkan logo situs dengan nama situs sebagai teks alternatif. Gambarnya diambil dari `/api/v1/media/site/logo`, yang selalu menjawab dengan logo yang sedang dipakai.

- **Gambar beranda (migrasi `000041_organizer_hero`)**: ganti atau matikan ilustrasi bawaan di **Pengaturan › Gambar beranda**, lewat `POST`/`PUT`/`DELETE /api/v1/organizer/hero`, atau lewat MCP (`kind: "hero"` dan tool baru `set_hero_visibility`; kini 18 tool). Gambar ini juga tampil di halaman masuk dan di acara tanpa banner. Metadata foto dihapus saat diunggah.
- **Gambar tautan (`og:image`) mengikuti situs**: banner acara, lalu gambar beranda, lalu logo, lalu ilustrasi bawaan. Instalasi yang sudah memasang logo tanpa gambar beranda kini membagikan logonya. `robots.txt` kini mengizinkan perayap membaca gambar situs dan banner acara, sehingga gambarnya tidak terblokir di pratinjau tautan; `/api/` lainnya tetap ditutup.

### Diubah
- **Email akun** (verifikasi, atur ulang kata sandi, tautan masuk, perubahan kata sandi dan email) kini berbahasa Indonesia serta memakai kepala dan kaki yang sama dengan email tiket. Tautannya tidak berubah.
- **Nama pengirim email mengikuti nama aplikasi** dari Pengaturan, termasuk bila `FROM_ADDRESS` sudah memuat nama. Alamatnya tetap dari `FROM_ADDRESS`. Nama di `FROM_ADDRESS` hanya dipakai sebelum identitas disimpan.
- Email, tiket PDF, badge, dan sertifikat memakai "Penyelenggara acara", bukan "Eventin", selama identitas belum disimpan.
- Nama aplikasi dan nama penyelenggara yang memuat baris baru atau karakter kontrol ditolak dengan HTTP 400, lewat Pengaturan, API, maupun MCP. Nama lama yang sudah tersimpan dibersihkan saat dipakai di subjek dan nama pengirim email.
- Batas waktu di email daftar tunggu ditulis seperti jadwal acara, misalnya "Ahad, 1 Agustus 2027 · 09.00 WIB".
- Subjek email penggantian tiket memakai nama penyelenggara, dan lampiran QR bernama `tiket-qr.png`; sebelumnya keduanya memuat nama Eventin.
- Nama situs dan logo dari server langsung dipakai saat halaman dimuat, sehingga nama bawaan tidak sempat tampil.

## [1.0.0] — 2027-01-02

Isi rilis ini sebelumnya tercatat di bagian Unreleased.

### Perhatian sebelum memperbarui
- **Cadangkan database terlebih dahulu** sebelum memperbarui versi dan menjalankan migrasi (`000038` dan `000039`). Rollback migrasi `000039.down.sql` akan **menghapus seluruh riwayat tampilan**; ekspor konfigurasi terlebih dahulu bila perlu.
- **Semua kunci API lama dicabut.** Migrasi `000038_api_key_principal` mencabut setiap kunci API yang masih aktif saat migrasi berjalan, termasuk yang punya pemilik. Integrasi yang memakainya akan ditolak dengan HTTP 401 setelah pembaruan. Buat kunci baru melalui **Pengaturan** (`/settings`), lalu ganti kunci di setiap integrasi.
- **Judul tautan yang dibagikan** (judul di HTML server dan `og:title`) kini memakai nama aplikasi (`app_name`) dari **Pengaturan**, atau `seo.title` yang diterbitkan pada `/` dan `/embed/agenda`. Judul tab browser di kedua halaman itu sama dengan judul dari server.

### Ditambahkan
- **Integrasi Agent AI, MCP, dan kustomisasi storefront (PR #64–#81, migrasi `000038`–`000039`)**:
  - Endpoint `GET /api/v1/installation`, autentikasi kunci API ber-scope (`events.view`, `storefront.edit`, `storefront.publish`) yang dihitung dari irisan scope kunci dan izin pembuatnya (`IsSuperuser` selalu `false`), serta UI pengelolaan kunci API (termasuk opsi **Tanpa kedaluwarsa** dengan peringatan dan badge) di `/settings`.
  - Paket `server/internal/lib/storefront` (skema JSON v1, validasi OKLCH dan kontras WCAG, konstanta kode galat di `server/internal/lib/storefront/errors.go`, ekspor/impor `eventin.storefront`, token pratinjau HMAC-SHA256 30 menit).
  - Endpoint REST `/api/v1/storefront/*`, penyuntikan CSS `.light-scope` dan SEO server-side di `server/internal/web`, serta UI **Riwayat tampilan** (pratinjau dan pemulihan revisi) di `/settings`. Akun yang hanya memiliki izin `storefront.*` dibatasi hanya pada `/settings` bagian tampilan; melihat riwayat butuh `storefront.edit`, sedangkan memulihkannya lewat UI butuh `storefront.edit` dan `storefront.publish`.
  - Server MCP (Streamable HTTP) di `/mcp` berisi 15 tool Tahap 0 dan Tahap 1, lengkap dengan penerusan header `Retry-After` pada respons 429 untuk tool Tahap 1. Panduan lengkap tersedia di [docs/agent-mcp.md](docs/agent-mcp.md).
  - Kunci yang hanya punya `storefront.publish` dapat menerbitkan dan memulihkan tampilan lewat tool MCP, tetapi tidak dapat membaca atau mengubah draf.
  - Tab pratinjau membuang token dan kembali ke tampilan yang sedang tayang saat token kedaluwarsa, tanpa perlu dimuat ulang. Judul SEO pratinjau hanya dipakai di `/`.
  - Keterbatasan yang diketahui: seluruh pembatas laju berjalan di memori per replika; token pratinjau berlaku sampai habis waktu 30 menit dan tidak bisa dicabut lebih awal.
  - Saat tema storefront tayang, halaman login `/sign-in` dan `/admin` mengikuti tema itu dan selalu terang. Tanpa tema, tampilannya tetap mengikuti pilihan mode terang atau gelap.
- **PR #9 (`699640d`) — Wave akhir roadmap**:
  - Enkripsi kredensial tiket (`token` dan `code`) saat disimpan (at rest) dengan AES-256-GCM berawalan `enc:v1:` (`TICKET_ENCRYPTION_KEY`, fallback HKDF dari `APP_SECRET`) beserta unit test (`SEC-01`, `e4119ec`, `cb3b43f`).
  - Tombol **Lanjutkan dengan Google** dan pemberitahuan verifikasi email pada halaman `/sign-in` (`b44672e`).
  - Scaffold konfigurasi minimal Tauri v2 di `web/src-tauri/` (`tauri.conf.json`, `Cargo.toml`, `src/main.rs`, `src/lib.rs`, `capabilities/default.json`) mengacu pada [docs/build-apk-tauri.md](docs/build-apk-tauri.md) (`fc3c6ba`).
- **PR #10 (`5eb7fa5`) — Persistensi unggahan & env Compose**: volume persisten `uploads` (`/app/uploads`) serta penerusan variabel environment opsional (`TICKET_ENCRYPTION_KEY`, `TRUSTED_PROXIES`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`) di `compose.local.yml` dan penyesuaian `server/Dockerfile` (`3bf8594`).
- **PR #11 (`6a810cd`) — Skrip uji beban**: penambahan flag `--area` dan deteksi otomatis kuota area ikhwan/akhwat di `scripts/loadtest/loadtest.mjs` (`4b02c2e`).
- **PR #12 (`9d80221`) — Poles antarmuka dashboard & seri kajian**: tampilan `EventCard`, badge, metrik konversi, dan grup sidebar yang lebih ringkas serta perapihan tata letak `/series` (header, kartu KPI, dan tabel) (`5b9ea94`, `3c76016`).

### Diperbaiki
- **PR #13 (`c9925e9`) — Perbaikan 3 bug P0 (evaluasi Codex Astra 6.3)**: penyelesaian temuan P0-1, P0-2, dan P0-3 pada kuota sesi/area, akses check-in, dan penyimpanan jawaban/undangan daftar tunggu (migrasi `000029_waitlist_answers_invite`) (`56a10a9`).
- **PR #14 (`d966e3b`) — Perbaikan P1 wave 1**: idempotensi & penguncian transaksi check-in (P1-1), pembersihan payload `ticket_codes` pada `email_jobs` setelah terkirim (P1-3 / SEC-02), penghitungan `checked_out` pada laporan acara, pengabaian check-in `undone` pada RSVP, serta penyalinan pengaturan lengkap saat duplikasi acara (`b196cc8`, `89c2bd1`).
- **PR #15 (`10a61a3`) — Perbaikan P1 wave 2**:
  - Isolasi penyimpanan antrean check-in offline per pengguna, redaksi kredensial setelah sinkronisasi, dan penambahan eksekusi tes web pada `Makefile` (`c38ca84`).
  - Reservasi kuota pada penawaran daftar tunggu (waitlist), penyaringan impor peserta aktif, dan sinkronisasi pengingat tiket (`1ee2c47`).
  - Pemulihan tiket keluarga berdasarkan `registration_id` serta pembaruan dokumentasi operasional di [docs/operasional-dan-rilis.md](docs/operasional-dan-rilis.md) (`9411d98`).
- **P2 Google OAuth & rekonsiliasi dokumentasi (`fix/p2-google-and-docs`)**:
  - Endpoint `GET /api/v1/member-options` kini mengembalikan field `google_enabled` secara eksplisit (`true` hanya jika `GOOGLE_CLIENT_ID` dan `GOOGLE_CLIENT_SECRET` terkonfigurasi), dan tombol **Lanjutkan dengan Google** di `/sign-in` menunggu opsi dimuat serta hanya tampil bila `google_enabled === true`.
  - Rekonsiliasi status temuan pada [docs/audit-keamanan-v1.md](docs/audit-keamanan-v1.md) (`BUG-01` selesai di PR #8, `SEC-02` tuntas termasuk pembersihan `ticket_codes` di PR #14) dan pembaruan [docs/fitur.md](docs/fitur.md) untuk rilis terbaru.

## [v0.7-fondasi] — 2026-12-27 (PR #8 · `30296c1`)

Hardening keamanan pasca-audit v1.0, pembersihan lisensi/layer, dan fondasi check-in offline v0.7.

### Ditambahkan
- Antrean scan check-in offline persisten berbasis `localStorage` dengan `X-Idempotency-Key` (UUID v4), deteksi koneksi online/offline, sinkronisasi otomatis lewat mutasi TanStack Query, tampilan konflik server (`OfflineCheckInPanel.tsx`), dan unit test (`826108f`, `e7eb54e`).
- Panduan persiapan build APK Android ringan menggunakan Tauri 2 di [docs/build-apk-tauri.md](docs/build-apk-tauri.md) (`826108f`).

### Diperbaiki
- Hardening keamanan lanjutan (`5c24897`): pembersihan payload sensitif `email_jobs` saat status `sent` (SEC-02), sanitasi `RichTextEditor` di sisi klien (SEC-04), rate limit khusus `POST /api/v1/events/:slug/ticket-requests` (SEC-06), header `Cache-Control: no-store` untuk daftar internal `staff`, `volunteers`, dan `waitlist` (SEC-07), serta pengisian `event_id` pada antrean email pemulihan tiket (SEC-08).
- Verifikasi lisensi dependensi npm, penambahan barrel re-export layer API web (`models`, `queries`, `services`), dan perbaikan pembacaan named path parameter (`registrationId`, `certificateId` / BUG-01) pada `pathID` beserta unit test (`5cde4d8`).

## [v1.0-prep] — 2026-12-27 (PR #7 · `843e254`)

Persiapan rilis v1.0 (dokumentasi operasional, lisensi, seed demo, skrip uji beban, dan audit keamanan awal).

### Ditambahkan
- Dokumentasi operasional dan rilis di [docs/operasional-dan-rilis.md](docs/operasional-dan-rilis.md) (instalasi Docker, Resend, Google OAuth, migrasi `000001`–`000028`, pencadangan/pemulihan PostgreSQL, pembaruan versi, dan persiapan build APK) (`18637f1`).
- Berkas `CHANGELOG.md` yang merangkum rilis v0.1–v0.8 (`18637f1`).
- Dokumentasi lisensi dan atribusi dependensi di [docs/lisensi-dan-atribusi.md](docs/lisensi-dan-atribusi.md), data contoh sintetis di `scripts/seed-demo.sql`, serta skrip uji beban di `scripts/loadtest/` (`0f28ade`).
- Laporan audit keamanan v1.0 di [docs/audit-keamanan-v1.md](docs/audit-keamanan-v1.md) (`c46c808`).

### Diubah
- Pembaruan status checklist pada [docs/fitur.md](docs/fitur.md) sesuai fitur yang telah di-merge ke `main` (`18637f1`).

### Diperbaiki
- Penambahan middleware `m.SuperUser` pada `POST /api/v1/email-template/preview` (SEC-03) dan header `Cache-Control: no-store` pada `GET /api/v1/email-jobs` serta `GET /api/v1/events/:id/email-jobs` (SEC-05) (`c46c808`).

## [v0.8] — 2026-12-27 (PR #6 · `4188332`)

Fitur khusus kegiatan Islam dan operasional lanjutan untuk kajian berseri.

### Ditambahkan
- Rekap kebutuhan konsumsi otomatis dari pendaftaran aktif, termasuk anggota keluarga (`0ed4ec5`, migrasi `000024`).
- Penukaran QR konsumsi secara atomik lengkap dengan panel pemindai admin tanpa mengubah status check-in (`72a8b97`, migrasi `000025`).
- Manajemen relawan, pembagian tugas, dan jadwal shift panitia (`b4bf419`, migrasi `000026`).
- Akses materi kajian (PDF dan rekaman) khusus untuk jamaah yang telah check-in (`bdf28e2`, migrasi `000027`).
- Kajian berseri dengan pelacakan kehadiran lintas pertemuan dan penerbitan sertifikat kehadiran PDF berdasarkan ambang persentase (`863dfab`, migrasi `000028`).
- Penampilan tanggal Hijriah bersama tanggal kalender Masehi di antarmuka web (`1a768ce`).

## [v0.6] — 2026-12-27 (PR #5 · `b5d3807`)

Operasional hari-H, pemantauan kehadiran langsung, dan pelaporan acara.

### Ditambahkan
- Pencarian peserta berdasarkan nama atau nomor telepon langsung dari layar check-in (`0fb0308`).
- Penugasan petugas per gerbang/sesi dan pencatatan riwayat scan per petugas (`26885f7`, migrasi `000022`).
- Laporan registrasi harian dan grafik kedatangan (check-in) per jam (`c2729ef`).
- Koreksi check-in dengan catatan audit, fitur check-out, dan izin masuk kembali sesuai aturan acara (`28b25b9`, migrasi `000023`).
- Mode kios mandiri (self-service check-in) dan dukungan pemindai keyboard-wedge (USB/Bluetooth) (`668a421`).
- Monitor kehadiran langsung dengan statistik per sesi, gerbang, dan petugas (`012fb08`).
- Metrik jamaah baru vs kembali serta konversi kunjungan halaman menjadi pendaftar pada laporan acara (`fdf24ed`).
- Cetak tanda nama peserta PDF satuan maupun massal untuk kebutuhan di lokasi (`0c07dc9`).

## [v0.5] — 2026-12-27 (PR #4 · `5508ca3`)

Komunikasi tiket, antrean email latar belakang, dan pembuatan PDF/QR massal.

### Ditambahkan
- Templat pesan WhatsApp yang dapat diedit dan tombol bagikan tiket (`0ff0066`, migrasi `000018`).
- Templat email HTML beridentitas penyelenggara dan antrean pengiriman email di latar belakang dengan percobaan ulang (`c7919be`, migrasi `000019`).
- Pengingat acara otomatis (H-1 dan menjelang acara) sesuai zona waktu serta pengumuman perubahan jadwal (`e155fb6`, migrasi `000020`).
- Halaman dan endpoint riwayat pengiriman email berpaginasi beserta status dan alasan kegagalan (`efecde7`).
- Unduhan PDF tiket beridentitas penyelenggara dan paket ZIP QR massal (`1e4ca4b`, migrasi `000021`).

## [v0.4] — 2026-12-27 (PR #3 · `bba9fbc`)

Registrasi keluarga, kuota per sesi/area, RSVP, daftar tunggu, dan undangan privat.

### Ditambahkan
- Registrasi keluarga dengan batas tiket per kontak yang dapat dikonfigurasi (`237ad3c`, migrasi `000013`).
- Kuota terpisah per sesi dan area ikhwan/akhwat lengkap dengan info sesi serta gerbang pada tiket (`146afd7`, migrasi `000014`).
- RSVP hadir/tidak hadir dan pembatalan mandiri per peserta dengan pengembalian kuota (`2db3e7c`, migrasi `000015`).
- Daftar tunggu (waitlist) otomatis FIFO dengan penawaran klaim berbatas waktu (`3e793fa`, migrasi `000016`).
- Undangan privat dengan tautan unik, kode undangan, dan persetujuan registrasi oleh admin (`96020fa`, migrasi `000017`).

## [v0.3] — 2026-12-27 (PR #2 · `1570285`)

Pengelolaan acara lanjutan, formulir dinamis, direktori reusable, dan analitik kunjungan.

### Ditambahkan
- Siklus hidup acara: pembatalan, arsip, dan penghapusan draf kosong dengan konfirmasi (`9d812a9`, migrasi `000006`).
- Unggah poster/banner acara dan editor deskripsi teks berformat yang disanitasi (`7dcb412`, migrasi `000007`).
- Duplikasi acara dan pembuatan jadwal berulang (`2f2cc4a`).
- Rundown acara dan jadwal multi-sesi (`8694750`, migrasi `000008`).
- Pembangun formulir registrasi dinamis dengan kondisi kemunculan dan aturan kelayakan (`d4255d4`, migrasi `000009`).
- Direktori pemateri/ustaz dan lokasi yang dapat dipakai ulang termasuk tautan Google Maps (`6110faf`, migrasi `000010`).
- Kustomisasi halaman acara, tautan tambahan HTTPS, dan informasi khusus pemegang tiket (`3b02577`, migrasi `000011`).
- Pelacakan kunjungan halaman acara harian dan rasio konversi (`6dab004`, migrasi `000012`).

## [v0.2] — 2026-12-27 (PR #1 · `b620fdd`)

Manajemen peserta dan impor/ekspor data. (Catatan: aktivasi verifikasi email Resend dan tombol Google OAuth di `/sign-in` masih menunggu penyelesaian konfigurasi/UI.)

### Ditambahkan
- Tabel pengelolaan peserta per acara, pencarian/filter status, detail/edit, tambah peserta manual, pencabutan tiket, dan kirim ulang tiket (`33dc903`).
- Impor peserta CSV/XLSX dengan pratinjau, deteksi duplikat, alasan penolakan per baris, dan validasi kuota atomik (`ae12e47`).
- Tindakan massal (kirim ulang/cabut) dan ekspor XLSX yang aman terhadap injeksi formula spreadsheet (`05c4394`).
- Direktori jamaah lintas acara dengan kontrol hak akses per acara (`d2dc295`).

## [v0.1] — 2026-12-27

Rilis fondasi web Eventin dari Govi Starter Kit.

### Ditambahkan
- Inisialisasi Eventin dari Govi Starter Kit beserta roadmap QR event (`86a4d77`, migrasi `000001`–`000005`).
- Registrasi acara tamu, tiket QR dan kode manual, portal member, check-in daring, profil penyelenggara, dan dashboard panitia (`9c9c0e1`).
- Penyederhanaan guard event API dan pengujian request ID check-in (`83c6e2b`).
- Pemisahan tanggung jawab halaman/UI dan utilitas form bersama di aplikasi web (`360efb2`).
- Penegakan standar kode dengan Git hooks, ESLint, dan pemeriksaan batas ukuran file sumber (`262f741`).
