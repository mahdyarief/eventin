# Roadmap Eventin

**Rekomendasi rilis pertama** — selesaikan satu alur kajian gratis dari publikasi sampai rekap kehadiran. Prioritasnya antrean pintu masuk tetap bergerak saat jamaah datang berombongan. Rancangan awal mengasumsikan petugas terhubung ke server selama check-in.

## Rilis 0.1 · Web untuk jamaah dan panitia

Urutan di bawah sekaligus menjadi daftar pekerjaan yang bisa diambil kontributor. Setiap baris berisi satu hasil yang bisa didemonstrasikan.

| Urutan | Kebutuhan | Kriteria penerimaan |
| --- | --- | --- |
| 1 | Panitia menerbitkan kajian | Buat draf berisi judul, pemateri, lokasi, petunjuk gerbang, waktu beserta zona waktu, periode pendaftaran dan kuota. Hanya acara terbit yang punya halaman publik. Panitia bisa menutup pendaftaran sambil tetap menerima check-in. |
| 2 | Jamaah mendaftar dari tautan yang dibagikan melalui WhatsApp | Nama dan email cukup untuk satu tiket per email per acara. Nomor WhatsApp opsional. Pendaftaran tanpa akun menghasilkan QR di layar dan tiket yang bisa disimpan. Jika kuota terakhir diperebutkan, satu tiket terbit. |
| 3 | Jamaah kehilangan tiket | Kirim salinan melalui email. Jika jamaah meminta penggantian, kirim QR baru ke alamat terdaftar dan cabut QR lama. Pengiriman ulang tidak mengurangi kuota. |
| 4 | Petugas menjaga beberapa pintu | Pengelola menugaskan petugas per acara. Kamera HP atau kode manual memberi hasil diterima, sudah masuk beserta waktunya, tiket dicabut, atau salah acara. Gunakan teks dan ikon agar status tetap jelas di bawah matahari. |
| 5 | Panitia memantau peserta | Tampilkan kuota tersisa, tiket aktif, jumlah hadir, dan waktu pembaruan terakhir. Dua scan serentak untuk tiket yang sama menambah kehadiran satu kali. Hanya pengelola yang bisa mengekspor CSV. |

**Uji lapangan pertama.** Gunakan satu kajian berkuota kecil dan dua HP pada Wi-Fi yang sama. Simpan satu tiket sebagai gambar lalu matikan data di HP jamaah. Petugas pertama memindai gambar itu, petugas kedua mencoba kode yang sama. Cocokkan waktu masuk dan rekap. Ulangi saat kamera ditolak dan saat koneksi petugas putus. [Skenario teknis](arsitektur.md#pengujian).

## Rilis 0.2 · Kebutuhan acara berulang dan APK panitia

- **Sesi dan area.** Izinkan panitia membuat pilihan sesi atau area ikhwan dan akhwat bila tata ruang memerlukannya. Terapkan kuota per pilihan dan tampilkan gerbang yang tepat pada tiket.
- **Pendaftaran keluarga.** Satu kontak dapat memegang beberapa tiket bernama. Hitung kuota per orang dan beri QR terpisah agar anggota keluarga dapat datang sendiri. Perbarui aturan satu tiket per email sebelum mengaktifkan fitur ini.
- **Pembatalan dan daftar tunggu.** Lepaskan tempat setelah pembatalan. Tawarkan ke peserta berikutnya dengan batas waktu dan catat kapan tawaran berakhir.
- **APK Android dengan Tauri.** Kemas layar masuk, pemilih acara, scanner, dan pencarian manual. Gunakan komponen React yang sama dengan web. Ukur ukuran APK per ABI, waktu buka kamera, dan kecepatan pemindaian di HP panitia kelas bawah.

## Tahap berikutnya · Lokasi dengan internet terbatas

Mulai dari mode daring dengan status koneksi yang jelas. Bila lokasi sering kehilangan sinyal, uji server lokal yang dapat dijangkau semua pintu. Untuk operasi sepenuhnya offline, pelajari antrean pretixSCAN. Dua HP terputus dapat menerima tiket yang sama sebelum sinkronisasi. Panitia perlu melihat status sementara, konflik dan hasil rekonsiliasi. Kios mandiri masuk tahap ini bila uji lapangan menunjukkan kebutuhan.

## Peta referensi

Tautan mengarah ke revisi yang ditinjau. Gunakan perilaku produk sebagai acuan untuk implementasi Go dan React milik Eventin. Setiap sumber memiliki ketentuan penggunaan sendiri. Khusus undangan-event, lisensinya meminta izin untuk penggunaan komersial atau lebih dari satu acara.

| Repo | Fitur yang bisa dipelajari untuk Eventin | Lisensi |
| --- | --- | --- |
| Nexo Events | [Kuota dan registrasi](https://github.com/nexo-tools/nexo-events/blob/3ae2eb6a7b804840e2e29e77e5666002ea66c7ea/app/Services/EventRegistrar.php#L39), [check-in](https://github.com/nexo-tools/nexo-events/blob/3ae2eb6a7b804840e2e29e77e5666002ea66c7ea/app/Services/TicketCheckin.php#L78) dan [penggantian QR](https://github.com/nexo-tools/nexo-events/blob/3ae2eb6a7b804840e2e29e77e5666002ea66c7ea/app/Services/TicketResender.php). | [MIT](https://github.com/nexo-tools/nexo-events/blob/3ae2eb6a7b804840e2e29e77e5666002ea66c7ea/LICENSE) |
| pretix | [Validasi check-in](https://github.com/pretix/pretix/blob/8dcb625506a15b14844488c6c48b9198f7b8dfb3/src/pretix/base/services/checkin.py#L890) untuk aturan masuk per sesi dan pertanyaan tambahan. | [Ketentuan per komponen](https://github.com/pretix/pretix/blob/8dcb625506a15b14844488c6c48b9198f7b8dfb3/LICENSE) |
| pretixscan-android | [Pemindai kamera Android](https://github.com/pretix/libpretixui-android/blob/6db49751d81a5524f9b2f9085d35daf7d2d6a722/libpretixui-android/src/main/java/eu/pretix/libpretixui/android/scanning/ScannerView.kt) dan [antrean check-in lokal](https://github.com/pretix/pretixscan-android/blob/618ae64f1bed995e46619d7d306056c30f73dfcf/pretixscan/app/src/main/sqldelight/eu/pretix/pretixscan/sqldelight/ScanQueuedCheckIn.sq) untuk lokasi dengan sinyal terbatas. | [Apache 2.0](https://github.com/pretix/pretixscan-android/blob/618ae64f1bed995e46619d7d306056c30f73dfcf/LICENSE) |
| Hi.Events | [Formulir bersyarat](https://github.com/HiEventsDev/Hi.Events/blob/dd228467c354171054f183990d590ef9dbc5b35d/frontend/src/components/forms/QuestionForm/ConditionFields.tsx) dan [pemindai React](https://github.com/HiEventsDev/Hi.Events/blob/dd228467c354171054f183990d590ef9dbc5b35d/frontend/src/components/layouts/CheckIn/tabs/InlineCameraScanner.tsx). | [AGPL dan ketentuan atribusi](https://github.com/HiEventsDev/Hi.Events/blob/dd228467c354171054f183990d590ef9dbc5b35d/LICENCE) |
| ticket-checkin | [Panel pemindaian QR](https://github.com/dtinth/ticket-checkin/blob/a3d4364b0219f0b9b8b8b847979a3f7965601660/src/home-page/QRCheckinPanel.tsx), [input manual](https://github.com/dtinth/ticket-checkin/blob/a3d4364b0219f0b9b8b8b847979a3f7965601660/src/home-page/ManualCheckinPanel.tsx) dan [kios](https://github.com/dtinth/ticket-checkin/blob/a3d4364b0219f0b9b8b8b847979a3f7965601660/src/checkin-kiosk/index.tsx). | [MIT](https://github.com/dtinth/ticket-checkin/blob/a3d4364b0219f0b9b8b8b847979a3f7965601660/LICENSE) |
| QRTicketify | [Pengiriman tiket](https://github.com/RyderAsKing/QRTicketify/blob/b9a6e0b7db3964ee8d444ddf51d5675dc1041723/app/Mail/TicketConfirmation.php) dan [template email](https://github.com/RyderAsKing/QRTicketify/blob/b9a6e0b7db3964ee8d444ddf51d5675dc1041723/resources/views/mail/ticket.blade.php). | [MIT](https://github.com/RyderAsKing/QRTicketify/blob/b9a6e0b7db3964ee8d444ddf51d5675dc1041723/LICENSE) |
| undangan-event | [Konfirmasi kehadiran](https://github.com/hrmnpttr/undangan-event/blob/669565bd0e8a8b6ab1cd77d95e741daa7fa89dd2/app/Livewire/Undangan.php) dan [pemindai panitia](https://github.com/hrmnpttr/undangan-event/blob/669565bd0e8a8b6ab1cd77d95e741daa7fa89dd2/app/Filament/Pages/ScanQr.php) dalam Bahasa Indonesia. | [Ketentuan penggunaan dan atribusi](https://github.com/hrmnpttr/undangan-event/blob/669565bd0e8a8b6ab1cd77d95e741daa7fa89dd2/LICENSE) |
