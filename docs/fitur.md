# Roadmap Eventin

Eventin melayani satu penyelenggara per instalasi. Halaman utama menampilkan identitas, kontak, dan agenda penyelenggara. Jamaah dapat mencari acara berdasarkan judul, pemateri atau lokasi. [Konfigurasi halaman utama](../README.md#identitas-landing-page).

Roadmap ini menjadi acuan prioritas untuk instalasi mandiri masjid dan komunitas. Nomor versi menunjukkan urutan target yang diusulkan. Tandai tugas selesai setelah kriteria penerimaan teruji dan perbarui status di sini saat rilis.

## Urutan rilis

| Target | Fokus | Hasil untuk pengguna |
| --- | --- | --- |
| [v0.1](#v01) | Web dasar | Jamaah mendapat tiket dan panitia memeriksa QR secara daring. |
| [v0.2](#v02) | Akun dan peserta | Panitia bisa mencari dan memperbaiki pendaftaran tanpa mengolah CSV di luar aplikasi. |
| [v0.3](#v03) | Acara dan formulir | Panitia bisa memakai ulang jadwal, pemateri, lokasi dan pertanyaan. |
| [v0.4](#v04) | Keluarga dan kapasitas | Setiap orang punya tiket sesuai sesi dan area. Tempat kosong bisa ditawarkan kembali. |
| [v0.5](#v05) | Tiket dan komunikasi | Panitia bisa membagikan tiket, mengirim pengingat dan memeriksa kegagalan pengiriman. |
| [v0.6](#v06) | Operasional dan laporan | Panitia bisa mengelola beberapa pintu dan memantau kedatangan. |
| [v0.7](#v07) | Android dan offline | Petugas bisa memindai saat koneksi terputus dan menyelesaikan konflik setelah sinkronisasi. |
| [v0.8](#v08) | Kegiatan jamaah | Panitia bisa mengelola konsumsi, kajian berseri, materi dan sertifikat. |
| [v1.0](#v10) | Rilis stabil | Penyelenggara lain bisa memasang, menguji dan memperbarui Eventin sendiri. |

Lihat juga [fitur tanpa target versi](#lanjutan), [rancangan menu admin](#menu), dan [tujuh repo referensi](#peta-referensi).

**Prioritas pengerjaan** dimulai dari v0.2–v0.4. Di setiap rilis, P1 berarti prioritas tinggi, P2 sedang, dan P3 rendah. Kotak kosong mencakup pekerjaan baru maupun bagian yang masih perlu diselesaikan.

<a id="kegiatan-islam"></a>

## Fitur khusus kegiatan Islam

**Sepuluh fitur berikut telah disetujui untuk masuk dalam cakupan Eventin.** Status implementasi mengikuti daftar tugas di tiap rilis. Nomor versi masih berupa target.

| Target | Fitur yang disetujui |
| --- | --- |
| [v0.3](#v03) | Direktori ustaz dan pemateri |
| [v0.4](#v04) | Registrasi keluarga, kuota terpisah untuk area ikhwan dan akhwat |
| [v0.8](#v08) | Manajemen konsumsi, QR penukaran konsumsi, kajian berseri, sertifikat kehadiran, materi kajian, kalender Hijriah dan manajemen relawan |

<a id="v01"></a>

## Rilis 0.1 · Web untuk jamaah dan panitia

Alur web berikut tersedia untuk pengujian. Petugas perlu terhubung ke server saat memeriksa tiket.

| Urutan | Kebutuhan | Kriteria penerimaan |
| --- | --- | --- |
| 1 | Panitia menerbitkan kajian | Buat draf berisi judul, pemateri, lokasi, petunjuk gerbang, waktu beserta zona waktu, periode pendaftaran dan kuota. Hanya acara terbit yang punya halaman publik. Panitia bisa menutup pendaftaran sambil tetap menerima check-in. |
| 2 | Jamaah mendaftar dari tautan yang dibagikan melalui WhatsApp | Nama dan email cukup untuk satu tiket per email per acara. Nomor WhatsApp opsional, kecuali panitia mewajibkannya untuk acara itu. Pendaftaran tanpa akun menghasilkan QR di layar dan tiket yang bisa disimpan. Jika kuota terakhir diperebutkan, satu tiket terbit. |
| 3 | Jamaah kehilangan tiket | Jika email aktif, kirim tautan pemulihan ke alamat terdaftar. Setelah konfirmasi, terbitkan QR baru dan cabut QR lama. Member terverifikasi juga bisa mengganti QR dari portal. Penggantian tidak mengurangi kuota. |
| 4 | Petugas menjaga beberapa pintu | Pengelola menugaskan petugas per acara. Kamera HP atau kode manual memberi hasil diterima, sudah masuk beserta waktunya, tiket dicabut, atau salah acara. Gunakan teks dan ikon agar status tetap jelas di bawah matahari. |
| 5 | Panitia memantau peserta | Tampilkan kuota tersisa, tiket aktif, jumlah hadir, dan waktu pembaruan terakhir. Dua scan serentak untuk tiket yang sama menambah kehadiran satu kali. Hanya pengelola yang bisa mengekspor CSV. |

**Uji lapangan pertama.** Gunakan satu kajian berkuota kecil dan dua HP pada Wi-Fi yang sama. Simpan satu tiket sebagai gambar lalu matikan data di HP jamaah. Petugas pertama memindai gambar itu, petugas kedua mencoba kode yang sama. Cocokkan waktu masuk dan rekap. Ulangi saat kamera ditolak dan saat koneksi petugas putus. [Skenario teknis](arsitektur.md#pengujian).

### Status implementasi saat audit

| Area | Status | Cakupan dan batasan |
| --- | --- | --- |
| Landing page | Tersedia | Agenda, pencarian dan identitas yang bisa diubah melalui Pengaturan. |
| Pengelolaan acara | Sebagian | Buat, lihat, edit, terbitkan dan tutup pendaftaran. HTM dicatat sebagai informasi, tanpa pembayaran. Penghapusan belum tersedia. |
| Registrasi tamu | Tersedia | Satu tiket per email per acara. Pemeriksaan kuota menangani pendaftaran serentak. |
| Login dan otorisasi | Tersedia | Member di `/sign-in`, admin dan panitia di `/admin`. Hak panitia dibatasi per acara. |
| Portal member | Tersedia | `/member` menampilkan tiket dan riwayat kehadiran berdasarkan email terverifikasi, termasuk tiket tamu. |
| Pendaftaran akun dan email tiket | Perlu konfigurasi | Formulir akun dan pengiriman email memerlukan Resend serta alamat pengirim. [Panduan akun](../README.md#akun-member). |
| Google OAuth | Perlu konfigurasi | Dukungan server, field eksplisit `google_enabled` pada `/api/v1/member-options`, serta tombol dan alur masuk member di `/sign-in` tersedia. Memerlukan kredensial `GOOGLE_CLIENT_ID` dan `GOOGLE_CLIENT_SECRET`. |
| Tiket | Tersedia | QR unik, unduhan PNG, penggantian QR dan penonaktifan kode lama. |
| Check-in | Tersedia daring | Kamera HP, kode manual dan pencegahan check-in ganda di server. |
| Pelaporan | Tersedia sebagian | Rekap dasar kehadiran dan ekspor CSV. Belum ada tabel pengelolaan peserta lengkap. |
| Android dan offline | Belum tersedia | Target v0.7. Menyimpan PNG di HP jamaah sudah bisa dilakukan tanpa APK. |

<a id="v02"></a>

## v0.2 · Akun dan manajemen peserta

Acuan utama dari Hi.Events, undangan-event dan Nexo Events.

- [ ] P1 · Aktifkan dan uji pendaftaran member dengan verifikasi email. Jelaskan di halaman masuk bila layanan email belum tersedia.
- [ ] P1 · Tambahkan **Lanjutkan dengan Google** di `/sign-in` untuk mendaftar atau masuk. Pertahankan login admin di `/admin`. _(Tombol & pengecekan eksplisit `google_enabled` sudah tersedia; menunggu konfigurasi kredensial & uji langsung.)_
- [x] P1 · Tampilkan tabel peserta per acara, pencarian nama, email atau nomor WhatsApp, serta filter hadir, belum hadir dan dibatalkan.
- [x] P1 · Buka detail, edit data, tambah peserta manual dan cabut tiket dari dashboard.
- [x] P1 · Impor CSV dan Excel dengan pratinjau, deteksi duplikat dan alasan penolakan per baris.
- [x] P1 · Kirim ulang tiket dari dashboard dengan konfirmasi yang menjelaskan jika QR lama akan nonaktif.
- [x] P2 · Tambahkan tindakan massal, ekspor XLSX dan direktori jamaah lintas acara dengan hak akses terbatas.

**Uji penerimaan.** Masuk sebagai member baru dan pastikan tiket tamu miliknya muncul setelah verifikasi. Coba impor file yang memuat duplikat saat kuota hampir penuh. Jumlah peserta tidak boleh melampaui kuota. Petugas acara lain tidak dapat membuka atau mengubah data tersebut.

<a id="v03"></a>

## v0.3 · Pengelolaan acara dan formulir

Acuan utama dari Hi.Events dan Nexo Events.

- [x] P1 · Unggah poster atau banner dan tulis deskripsi dengan editor teks berformat.
- [x] P1 · Duplikasi acara dan buat jadwal berulang, misalnya kajian setiap Jumat. Pisahkan pendaftaran setiap tanggal.
- [x] P1 · Susun rundown dan beberapa sesi dengan waktu, lokasi dan pemateri masing-masing.
- [x] P1 · Bangun formulir yang mendukung jenis input, pertanyaan wajib, kondisi kemunculan dan aturan kelayakan.
- [x] P1 · Dukung pembatalan dan arsip acara. Izinkan penghapusan draf kosong dengan konfirmasi agar riwayat peserta terjaga.
- [x] P2 · Simpan direktori ustaz atau pemateri dan lokasi yang bisa digunakan kembali, termasuk tautan Google Maps.
- [x] P2 · Kustomisasi halaman tiap acara, tautan informasi tambahan dan informasi khusus pemegang tiket.
- [x] P2 · Hitung kunjungan halaman acara untuk laporan konversi v0.6.

### Contoh formulir kajian keluarga

| Pertanyaan | Input | Aturan contoh |
| --- | --- | --- |
| Nama lengkap | Teks | Wajib |
| Email | Email | Kontak pemegang tiket |
| Nomor WhatsApp | Telepon | Opsional |
| Pilihan area | Ikhwan atau akhwat | Tampilkan jika lokasi membagi area |
| Domisili | Teks | Opsional |
| Membawa anak? | Ya atau tidak | Wajib untuk acara keluarga |
| Jumlah dan usia anak | Angka per anak | Hanya jika membawa anak |
| Pilihan sesi | Daftar sesi, misalnya Ba’da Subuh | Terhubung ke kuota pada v0.4 |
| Perlu konsumsi? | Kotak centang | Digunakan untuk rekap v0.8 |

**Uji penerimaan.** Duplikasi kajian beserta formulir tanpa menyalin peserta atau tiket. Jawaban “Tidak” menyembunyikan kolom anak dan server tidak mewajibkan kolom tersebut. Pertanyaan formulir saja belum memesan kuota tambahan.

<a id="v04"></a>

## v0.4 · Keluarga, kuota dan undangan

Acuan utama dari pretix, Hi.Events dan undangan-event.

- [x] P1 · Ganti batas satu tiket per email untuk acara yang mengizinkan pendaftaran keluarga. Satu kontak dapat memegang beberapa tiket bernama dengan QR terpisah.
- [x] P1 · Hitung kuota per orang, sesi dan area ikhwan atau akhwat. Cantumkan sesi serta gerbang pada tiket.
- [x] P1 · Tambahkan RSVP hadir atau tidak hadir dan pembatalan mandiri per peserta.
- [x] P1 · Saat penuh, buka daftar tunggu otomatis. Setelah pembatalan, tawarkan tempat sesuai antrean dan teruskan jika batas waktu habis.
- [x] P2 · Dukung undangan privat dengan tautan unik, kode undangan dan persetujuan registrasi oleh admin.

**Uji penerimaan.** Daftarkan keluarga dan pindai tiket anggotanya secara terpisah. Batalkan satu tiket dan pastikan hanya satu tempat kembali ke sesi dan area terkait. Dua permintaan serentak untuk tempat terakhir hanya menghasilkan satu tiket.

<a id="v05"></a>

## v0.5 · Tiket dan komunikasi

Acuan utama dari QRTicketify, Nexo Events dan undangan-event.

- [x] P1 · Bagikan tiket melalui WhatsApp menggunakan templat pesan yang dapat diedit.
- [x] P1 · Sediakan templat email HTML dan antrean pengiriman di latar belakang dengan percobaan ulang.
- [x] P1 · Jadwalkan pengingat H-1 dan menjelang acara sesuai zona waktu. Kirim pengumuman perubahan kepada peserta terdampak.
- [x] P2 · Tampilkan riwayat pengiriman, status dan alasan kegagalan.
- [x] P2 · Sediakan PDF tiket beridentitas penyelenggara dan pembuatan QR atau PDF massal.

**Uji penerimaan.** Simulasikan layanan email gagal lalu pulih. Percobaan ulang tidak membuat tiket baru. Perubahan jadwal memperbarui waktu pengingat. QR pada PDF dapat dipindai dengan kamera HP.

<a id="v06"></a>

## v0.6 · Operasional hari-H dan laporan

Acuan utama dari pretix, ticket-checkin dan Hi.Events.

- [x] P1 · Cari peserta berdasarkan nama atau nomor HP di layar check-in tanpa harus mengetahui kode tiket.
- [x] P1 · Tetapkan petugas per gerbang, periksa hak masuk per sesi dan catat riwayat scan per petugas.
- [x] P1 · Tampilkan grafik registrasi harian, kedatangan per jam, persentase hadir dan persentase peserta yang tidak datang.
- [x] P2 · Dukung koreksi check-in dengan catatan audit, check-out dan izin masuk kembali sesuai aturan acara.
- [x] P2 · Uji kios mandiri serta pemindai USB dan Bluetooth.
- [x] P2 · Tampilkan monitor kehadiran langsung, statistik per sesi, gerbang dan petugas.
- [x] P2 · Hitung jamaah baru dan kembali serta konversi pengunjung halaman menjadi pendaftar.
- [x] P3 · Cetak tanda nama peserta di lokasi.

**Uji penerimaan.** Pindai satu QR bersamaan di dua gerbang pada sesi yang sama. Kehadiran bertambah sekali. Koreksi menyimpan petugas, waktu dan alasan. Total pada monitor sesuai dengan ekspor pada waktu yang sama.

<a id="v07"></a>

## v0.7 · APK Android ringan dan check-in offline

Acuan utama dari pretixscan-android dan pretix.

- [ ] P1 · Kemas login, pemilih acara, kamera dan pencarian manual dalam APK Tauri dengan komponen React yang digunakan web. _(Scaffold `web/src-tauri/` sudah disiapkan; entry point Vite `dist-staff` dan build APK menyusul.)_
- [ ] P1 · Tampilkan status koneksi. Uji server lokal yang bisa dijangkau semua gerbang ketika akses internet terbatas. _(Indikator online/offline web sudah tersedia di PR #8; uji server lokal di perangkat fisik menyusul.)_
- [x] P1 · Simpan antrean scan offline secara persisten, tandai hasil sebagai sementara dan sinkronkan otomatis saat tersambung. _(Fondasi web PR #8 · `localStorage` + `X-Idempotency-Key` UUID v4; isolasi storage per pengguna & redaksi kredensial tersinkronisasi di PR #15.)_
- [x] P1 · Tampilkan konflik beserta keputusan server. Dua HP yang terputus bisa menerima QR yang sama sebelum sinkronisasi. _(Fondasi web PR #8 · `OfflineCheckInPanel.tsx`.)_
- [ ] P1 · Ukur ukuran APK rilis per ABI, waktu buka kamera dan kecepatan pemindaian pada HP kelas bawah.

**Uji penerimaan.** Pasang APK pada perangkat nyata. Uji izin kamera ditolak dan pemulihan sesi. Pindai QR yang sama di dua HP offline, tutup aplikasi, lalu hubungkan kembali. Antrean tetap tersimpan, server menghitung satu kehadiran dan petugas melihat konflik. Sinkronisasi ulang tidak menggandakan catatan.

<a id="v08"></a>

## v0.8 · Kebutuhan kegiatan Islam

Rilis ini mencakup tujuh dari [sepuluh fitur khusus kegiatan Islam](#kegiatan-islam). Direktori pemateri, registrasi keluarga dan kuota per area dijadwalkan lebih awal.

- [x] Hitung kebutuhan konsumsi per orang dari pendaftaran aktif, termasuk anggota keluarga. Perbarui rekap saat peserta membatalkan pendaftaran.
- [x] Sediakan QR penukaran konsumsi. Catat setiap jatah yang diambil dan tolak penukaran ganda tanpa mengubah status check-in.
- [x] Hubungkan pertemuan kajian berseri dan hitung kehadiran lintas pertemuan.
- [x] Terbitkan sertifikat otomatis sesuai ambang persentase kehadiran yang ditetapkan panitia.
- [x] Berikan akses materi PDF atau rekaman bagi jamaah yang hadir.
- [x] Tampilkan tanggal Hijriah bersama tanggal kalender Masehi.
- [x] Kelola relawan, pembagian tugas dan jadwal giliran panitia.

**Uji penerimaan.** Penukaran kedua untuk jatah yang sama ditolak tanpa mengubah catatan kehadiran. Untuk empat pertemuan dan ambang 75%, peserta yang hadir tiga kali memperoleh sertifikat, sedangkan peserta yang hadir dua kali belum memenuhi syarat.

<a id="v10"></a>

## v1.0 · Stabilisasi dan rilis open source

- [ ] Uji beban registrasi, perebutan kuota terakhir, scan serentak dan sinkronisasi. Publikasikan skenario, lingkungan dan hasil pengukuran. _(Skrip `scripts/loadtest/` tersedia dari PR #7; eksekusi pada instance uji menyusul.)_
- [ ] Tinjau otorisasi per acara, privasi data jamaah, keamanan QR, pemulihan akun dan pengelolaan rahasia. _(Audit statis selesai di PR #7; SEC-02–SEC-08 dan BUG-01 diperbaiki di PR #7–#8; SEC-01 enkripsi token di DB selesai di PR #9; pembersihan `ticket_codes` pada `email_jobs` di PR #14; isolasi/redaksi antrean offline di PR #15; pengujian dinamis pada instance live menyusul.)_
- [x] Dokumentasikan instalasi Docker, konfigurasi email dan OAuth, build APK, migrasi, pencadangan, pemulihan dan pembaruan versi. _(PR #7 · `docs/operasional-dan-rilis.md` dan PR #8 · `docs/build-apk-tauri.md`.)_
- [x] Periksa lisensi dan atribusi dependensi serta aset. Sediakan panduan kontribusi, catatan rilis dan data contoh sintetis. _(PR #7–#8 · `docs/lisensi-dan-atribusi.md`, `CHANGELOG.md`, `scripts/seed-demo.sql`.)_

**Uji penerimaan.** Dari instalasi bersih, ikuti dokumentasi untuk membuat acara, mendaftar, memindai tiket dan mengekspor laporan. Pulihkan cadangan dan cocokkan jumlah tiket serta kehadiran.

<a id="lanjutan"></a>

## Fitur lanjutan tanpa target versi

| Kelompok | Kandidat |
| --- | --- |
| Peserta | P3 · Transfer kepemilikan tiket, permintaan transportasi dan penginapan. |
| Pembayaran | Tiket berbayar, donasi, integrasi pembayaran, voucher, kode promo, invoice dan pengembalian dana. |
| Fasilitas | Pemesanan kursi tertentu, merchandise dan layanan tambahan. |
| Integrasi | Webhook (event belum dikirim), [kunci API dan server MCP untuk agent AI](agent-mcp.md) *(sudah tersedia untuk membaca, membuat, dan mengubah acara beserta posternya, tema, SEO, dan identitas situs)*, serta widget agenda. |
| Akun | Autentikasi dua faktor, izin yang lebih terperinci, penghapusan akun dan anonimisasi data. |

<a id="menu"></a>

## Rancangan menu admin

Struktur ini menggambarkan tujuan navigasi lintas rilis. Tampilkan menu sesuai fitur yang sudah tersedia dan hak pengguna.

| Menu | Halaman |
| --- | --- |
| Dashboard | Ringkasan acara dan kehadiran |
| Manajemen Acara | Daftar Acara, Kalender Masehi dan Hijriah, Kategori, Pemateri, Lokasi, Kajian Berseri, Materi Kajian |
| Operasional | Konsumsi, Penukaran QR, Relawan dan Jadwal Tugas |
| Peserta | Data Jamaah, Registrasi, Waiting List, Sertifikat Kehadiran, Import / Export |
| Check-in | QR Scanner, Check-in Manual, Riwayat Scan, Monitor Kehadiran |
| Komunikasi | Broadcast, Template WhatsApp, Template Email, Riwayat Pengiriman |
| Laporan | Registrasi, Kehadiran, Statistik Jamaah |
| Pengaturan | Identitas Penyelenggara, Tampilan Landing Page, Pengguna & Panitia, Role & Permission, Autentikasi, Integrasi, Audit Log |

## Pedoman implementasi

Pertahankan arsitektur monolit modular dengan Go, PostgreSQL dan React. Gunakan Tauri untuk APK. Server menjadi sumber utama untuk hak akses, kuota dan status tiket. Pakai ulang komponen web dan kontrak API untuk Android. Ikuti [AGENTS.md](../AGENTS.md) untuk clean code, SSOT, penggunaan ulang, pemisahan tanggung jawab dan batas 500 baris per file kode.

Setiap kontribusi perlu menyebutkan tugas yang ditangani dan menyertakan hasil pengujian terkait. Lihat [arsitektur](arsitektur.md) dan [panduan kontribusi](../CONTRIBUTING.md).

## Peta referensi

**Referensi lokal.** Dari root Eventin, buka `../event-apps-reference/README.md` untuk menemukan contoh implementasi dan pengujian. Folder `event-apps-reference` berada sejajar dengan `eventin`. Dari direktori dokumen ini, jalurnya adalah `../../event-apps-reference/`. Pembaca di GitHub dapat memakai tautan per fitur di tabel berikut.

Tautan mengarah ke revisi yang ditinjau. Gunakan perilaku produk sebagai acuan untuk implementasi Go dan React milik Eventin. Setiap sumber memiliki ketentuan penggunaan sendiri. Khusus undangan-event, lisensinya meminta izin untuk penggunaan komersial atau lebih dari satu acara.

| Repo dan folder lokal | Fitur yang bisa dipelajari untuk Eventin | Lisensi |
| --- | --- | --- |
| Nexo Events<br>`nexo-events/` | [Kuota dan registrasi](https://github.com/nexo-tools/nexo-events/blob/3ae2eb6a7b804840e2e29e77e5666002ea66c7ea/app/Services/EventRegistrar.php#L39), [check-in](https://github.com/nexo-tools/nexo-events/blob/3ae2eb6a7b804840e2e29e77e5666002ea66c7ea/app/Services/TicketCheckin.php#L78) dan [penggantian QR](https://github.com/nexo-tools/nexo-events/blob/3ae2eb6a7b804840e2e29e77e5666002ea66c7ea/app/Services/TicketResender.php). | [MIT](https://github.com/nexo-tools/nexo-events/blob/3ae2eb6a7b804840e2e29e77e5666002ea66c7ea/LICENSE) |
| pretix<br>`pretix/` | [Validasi check-in](https://github.com/pretix/pretix/blob/8dcb625506a15b14844488c6c48b9198f7b8dfb3/src/pretix/base/services/checkin.py#L890) untuk aturan masuk per sesi dan pertanyaan tambahan. | [Ketentuan per komponen](https://github.com/pretix/pretix/blob/8dcb625506a15b14844488c6c48b9198f7b8dfb3/LICENSE) |
| pretixscan-android<br>`pretixscan-android/` | [Pemindai kamera Android](https://github.com/pretix/libpretixui-android/blob/6db49751d81a5524f9b2f9085d35daf7d2d6a722/libpretixui-android/src/main/java/eu/pretix/libpretixui/android/scanning/ScannerView.kt) dan [antrean check-in lokal](https://github.com/pretix/pretixscan-android/blob/618ae64f1bed995e46619d7d306056c30f73dfcf/pretixscan/app/src/main/sqldelight/eu/pretix/pretixscan/sqldelight/ScanQueuedCheckIn.sq) untuk lokasi dengan sinyal terbatas. | [Apache 2.0](https://github.com/pretix/pretixscan-android/blob/618ae64f1bed995e46619d7d306056c30f73dfcf/LICENSE) |
| Hi.Events<br>`Hi.Events/` | [Formulir bersyarat](https://github.com/HiEventsDev/Hi.Events/blob/dd228467c354171054f183990d590ef9dbc5b35d/frontend/src/components/forms/QuestionForm/ConditionFields.tsx) dan [pemindai React](https://github.com/HiEventsDev/Hi.Events/blob/dd228467c354171054f183990d590ef9dbc5b35d/frontend/src/components/layouts/CheckIn/tabs/InlineCameraScanner.tsx). | [AGPL dan ketentuan atribusi](https://github.com/HiEventsDev/Hi.Events/blob/dd228467c354171054f183990d590ef9dbc5b35d/LICENCE) |
| ticket-checkin<br>`ticket-checkin/` | [Panel pemindaian QR](https://github.com/dtinth/ticket-checkin/blob/a3d4364b0219f0b9b8b8b847979a3f7965601660/src/home-page/QRCheckinPanel.tsx), [input manual](https://github.com/dtinth/ticket-checkin/blob/a3d4364b0219f0b9b8b8b847979a3f7965601660/src/home-page/ManualCheckinPanel.tsx) dan [kios](https://github.com/dtinth/ticket-checkin/blob/a3d4364b0219f0b9b8b8b847979a3f7965601660/src/checkin-kiosk/index.tsx). | [MIT](https://github.com/dtinth/ticket-checkin/blob/a3d4364b0219f0b9b8b8b847979a3f7965601660/LICENSE) |
| QRTicketify<br>`QRTicketify/` | [Pengiriman tiket](https://github.com/RyderAsKing/QRTicketify/blob/b9a6e0b7db3964ee8d444ddf51d5675dc1041723/app/Mail/TicketConfirmation.php) dan [template email](https://github.com/RyderAsKing/QRTicketify/blob/b9a6e0b7db3964ee8d444ddf51d5675dc1041723/resources/views/mail/ticket.blade.php). | [MIT](https://github.com/RyderAsKing/QRTicketify/blob/b9a6e0b7db3964ee8d444ddf51d5675dc1041723/LICENSE) |
| undangan-event<br>`undangan-event/` | [Konfirmasi kehadiran](https://github.com/hrmnpttr/undangan-event/blob/669565bd0e8a8b6ab1cd77d95e741daa7fa89dd2/app/Livewire/Undangan.php) dan [pemindai panitia](https://github.com/hrmnpttr/undangan-event/blob/669565bd0e8a8b6ab1cd77d95e741daa7fa89dd2/app/Filament/Pages/ScanQr.php) dalam Bahasa Indonesia. | [Ketentuan penggunaan dan atribusi](https://github.com/hrmnpttr/undangan-event/blob/669565bd0e8a8b6ab1cd77d95e741daa7fa89dd2/LICENSE) |
