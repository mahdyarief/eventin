# Panduan Operasional dan Rilis Eventin

Dokumen ini menjadi acuan bagi penyelenggara masjid atau komunitas untuk memasang, mengonfigurasi, mencadangkan, memulihkan, dan memperbarui Eventin di lingkungan mandiri. Untuk arsitektur teknis dan kontrak API, lihat [arsitektur.md](arsitektur.md) dan [README.md](../README.md).

## 1. Instalasi dengan Docker

Eventin menyediakan satu citra Docker multi-tahap ([server/Dockerfile](../server/Dockerfile)) yang membangun SPA React lalu menyematkannya ke dalam biner Go (`distroless/static-debian12:nonroot`). PostgreSQL 18 berjalan sebagai container terpisah.

### 1.1 Pengembangan lokal (hanya database)

Untuk pengembangan harian menggunakan `make dev`, jalankan PostgreSQL dengan [docker-compose.yml](../docker-compose.yml):

```sh
cp server/.env.example server/.env
cp web/.env.example web/.env
make install
make db-up
```

Container `eventin-postgres` diekspos di `127.0.0.1:5432` dengan volume `eventin-pgdata`.

### 1.2 Deployment mandiri penuh (`compose.local.yml`)

Untuk pengembangan lokal penuh dengan membangun image dari kode sumber, gunakan [compose.local.yml](../compose.local.yml). Untuk instalasi vendor menggunakan image rilis publik bernomor versi (`ghcr.io/mahdyarief/eventin`), lihat [instalasi-vendor.md](instalasi-vendor.md) dan [compose.release.yml](../compose.release.yml).

1. Siapkan berkas `.env.deploy` di root repo:

```env
POSTGRES_PASSWORD=ganti_dengan_kata_sandi_kuat
APP_SECRET=hasil_openssl_rand_hex_32
AUTH_BASE_URL=https://acara.contohmasjid.id
FROM_ADDRESS=noreply@contohmasjid.id
RESEND_API_KEY=re_xxxxxxxxx
SEED_ON_BOOT=true
SUPER_USER='admin@contohmasjid.id:<kata-sandi-anda>'
```

Buat nilai `APP_SECRET` yang acak:

```sh
openssl rand -hex 32
```

> **Catatan keamanan.** Kata sandi `SUPER_USER` wajib berukuran 12–128 karakter. Setelah boot pertama selesai dan akun super admin terbentuk, ubah `SEED_ON_BOOT=false` lalu jalankan ulang container `app` agar kata sandi tidak direset pada restart berikutnya. Jangan pernah meng-commit `.env.deploy` atau `.env.tunnel` ke Git.

2. Bangun dan jalankan container:

```sh
docker compose -f compose.local.yml --env-file .env.deploy up -d --build
```

3. Periksa status kesehatan aplikasi:

```sh
curl -fsS http://127.0.0.1:18081/health
```

Secara bawaan `compose.local.yml` memetakan port container `8080` ke `127.0.0.1:18081`. Letakkan di belakang reverse proxy HTTPS (Caddy, Nginx, atau Cloudflare Tunnel via `--profile tunnel` dan `.env.tunnel`). Jika berada di belakang reverse proxy, atur `TRUSTED_PROXIES` pada environment agar pembatasan laju (rate limit) membaca IP klien yang benar dari header `X-Forwarded-For`.

> **Catatan penyimpanan unggahan.** Poster/banner acara disimpan di `UPLOAD_DIR` (bawaan `./uploads`). Pastikan volume persisten dipasang untuk direktori ini pada server produksi agar file unggahan tidak hilang saat container dibuat ulang.

## 2. Konfigurasi Email (Resend)

Eventin memakai **Resend** melalui plugin email Authula dan antrean email latar belakang untuk:
- Verifikasi akun member dan reset kata sandi.
- Pengiriman tiket, tautan pemulihan tiket, dan kirim ulang tiket.
- Pengingat H-1/menjelang acara, pengumuman perubahan jadwal, penawaran daftar tunggu, dan persetujuan registrasi privat.

### Variabel yang diperlukan

| Variabel | Keterangan |
| --- | --- |
| `RESEND_API_KEY` | Kunci API dari dashboard Resend. Kosongkan hanya pada lingkungan uji tanpa pengiriman email. |
| `FROM_ADDRESS` | Alamat pengirim dari domain yang **sudah terverifikasi** di Resend (contoh: `noreply@contohmasjid.id`). Nama pengirim mengikuti nama aplikasi di Pengaturan. |
| `AUTH_BASE_URL` | Origin publik aplikasi (contoh: `https://acara.contohmasjid.id`). Dipakai untuk tautan verifikasi, reset kata sandi, dan tautan tiket. |

### Langkah verifikasi

1. Tambahkan domain pengirim di dashboard Resend dan selesaikan verifikasi DNS (SPF/DKIM/DMARC).
2. Isi `RESEND_API_KEY`, `FROM_ADDRESS`, dan `AUTH_BASE_URL` di `.env.deploy` (atau `server/.env`).
3. Buat ulang container `app` agar konfigurasi terbaca.
4. Uji dengan mendaftarkan akun member di `/sign-in` atau mengirim ulang tiket dari dashboard admin, lalu pantau status serta alasan kegagalan melalui halaman **Riwayat Pengiriman** email.

> Bila `RESEND_API_KEY` belum dikonfigurasi, pendaftaran tamu tetap berjalan dan kode QR langsung tampil di layar untuk disimpan sebagai gambar atau PDF.

## 3. Konfigurasi Google OAuth

Dukungan server untuk Google OAuth sudah tersedia melalui plugin OAuth2 Authula. Jika `GOOGLE_CLIENT_ID` dikosongkan, login Google dinonaktifkan secara otomatis (tercatat pada log startup: `google sign-in disabled: google-client-id is not set`).

> **Status saat ini.** Integrasi tombol **Lanjutkan dengan Google** di antarmuka `/sign-in` masih terdaftar sebagai tugas terbuka pada checklist [v0.2](fitur.md#v02). Konfigurasi kredensial di bawah ini dapat disiapkan sejak awal.

### Variabel yang diperlukan

| Variabel | Keterangan |
| --- | --- |
| `GOOGLE_CLIENT_ID` | Client ID OAuth 2.0 dari Google Cloud Console. |
| `GOOGLE_CLIENT_SECRET` | Client Secret OAuth 2.0. **Wajib diisi bersama `GOOGLE_CLIENT_ID`** (server akan gagal start jika hanya salah satu yang diisi). |
| `AUTH_BASE_URL` | Harus cocok dengan origin publik agar URL callback valid. |

### Langkah pengaturan di Google Cloud Console

1. Buka **APIs & Services → Credentials** dan buat **OAuth client ID** bertipe **Web application**.
2. Pada bagian **Authorized redirect URIs**, tambahkan:

```text
https://<domain-anda>/api/v1/auth/oauth2/callback/google
```

(Untuk pengembangan lokal: `http://localhost:8080/api/v1/auth/oauth2/callback/google`.)

3. Simpan `GOOGLE_CLIENT_ID` dan `GOOGLE_CLIENT_SECRET` ke `.env.deploy` atau `server/.env`, lalu restart aplikasi.

## 4. Migrasi Database (000001–000037)

Eventin menyertakan 37 migrasi SQL berpasangan (`up`/`down`) di [server/migrations](../server/migrations) yang disematkan ke dalam biner server. Saat `MIGRATE_ON_BOOT=true` (nilai bawaan di `compose.local.yml` dan `compose.release.yml`), migrasi berjalan otomatis setiap kali aplikasi dinyalakan.

### Daftar kelompok migrasi

| Versi | Cakupan |
| --- | --- |
| `000001`–`000005` | Fondasi v0.1: kategori, mirror `users` dan peran, tabel acara/pendaftaran/tiket/check-in, profil penyelenggara. |
| `000006`–`000012` | v0.3: siklus hidup acara (batal/arsip/hapus draf), konten & poster, sesi/rundown, formulir dinamis, direktori pemateri & lokasi, kustomisasi halaman, pencatatan kunjungan halaman. |
| `000013`–`000017` | v0.4: registrasi keluarga, kuota per sesi & area ikhwan/akhwat, RSVP & pembatalan mandiri, daftar tunggu otomatis (FIFO), undangan privat & persetujuan admin. |
| `000018`–`000021` | v0.5: templat WhatsApp, templat & antrean email latar belakang, pengingat & pengumuman perubahan, kredensial QR tersimpan untuk PDF/ZIP massal. |
| `000022`–`000023` | v0.6: penugasan petugas per gerbang/sesi & log scan, koreksi check-in beraudit, check-out, dan izin masuk kembali. |
| `000024`–`000028` | v0.8: manajemen konsumsi, penukaran QR konsumsi atomik, relawan & jadwal shift, materi kajian (PDF/rekaman), kajian berseri & sertifikat kehadiran PDF. |
| `000029`–`000032` | Penyempurnaan daftar tunggu, sertifikat seri & portal seri (`answers`, `invite_id`, `syllabus`, `is_public`, `is_series`). |
| `000033`–`000035` | RBAC dinamis, QR TOTP bergulir & check-in publik, webhook serta kunci API (`api_keys`). |
| `000036`–`000037` | Informasi tambahan acara (`hijri_date`, `end_time_label`) dan harga tiket informasi (`price`). |

### Perintah migrasi manual

Gunakan `server/Makefile` atau biner `migrate` untuk menjalankan migrasi secara manual:

```sh
# Terapkan semua migrasi up
make -C server db/migrations/up

# Terapkan migrasi beserta seeder idempoten
make -C server db/migrations/up/seed

# Perbaiki versi schema jika migrasi sebelumnya terhenti (misal ke versi 27)
make -C server db/migrations/force version=27

# Menggunakan biner di dalam container atau server tanpa source code
/app/migrate up
```

> **Peringatan.** Target `db/migrations/down` dan `db/migrations/refresh` akan menghapus seluruh data dan hanya dibatasi untuk `localhost`. Jangan pernah menjalankannya di lingkungan produksi.

## 5. Pencadangan dan Pemulihan PostgreSQL

### 5.1 Membuat cadangan (`pg_dump`)

Jalankan `pg_dump` dengan format custom (`-Fc`) agar mudah dipulihkan sebagian atau seluruhnya dan terkompresi:

```sh
mkdir -p backups
BACKUP_FILE="backups/eventin-$(date +%Y%m%d-%H%M%S).dump"

docker compose -f compose.local.yml --env-file .env.deploy exec -T db \
  pg_dump -U eventin -d eventin -Fc > "$BACKUP_FILE"

ls -lh "$BACKUP_FILE"
```

Jika menggunakan PostgreSQL di luar Docker:

```sh
pg_dump "$DB_DSN" -Fc -f "backups/eventin-$(date +%Y%m%d-%H%M%S).dump"
```

Jadwalkan pencadangan harian (misal via cron atau systemd timer) dan simpan salinan terenkripsi di luar server utama. Simpan minimal cadangan 7–30 hari terakhir.

### 5.2 Memulihkan cadangan (`pg_restore`)

> **Selalu uji pemulihan** di database terpisah terlebih dahulu sebelum menimpa database produksi.

1. Sebelum menghapus database, periksa seluruh isi berkas cadangan dengan `pg_restore -f /dev/null` (jangan memakai `--list`, karena hanya membaca daftar isi dan bisa meloloskan berkas yang terpotong):

```sh
docker compose -f compose.local.yml --env-file .env.deploy exec -T db \
  pg_restore -f /dev/null < backups/eventin-YYYYMMDD-HHMMSS.dump
```

2. Hentikan sementara layanan `app` agar tidak ada transaksi baru saat pemulihan. Bila sedang mundur versi, pastikan tag/image versi tujuan sudah dipilih terlebih dahulu sebelum langkah 4:

```sh
docker compose -f compose.local.yml --env-file .env.deploy stop app
```

3. Buat ulang database kosong lalu pulihkan dari berkas `.dump` (hindari `pg_restore --clean` agar tabel dari migrasi yang lebih baru tidak tertinggal dan merusak pembaruan berikutnya):

```sh
docker compose -f compose.local.yml --env-file .env.deploy exec -T db \
  dropdb -U eventin --force eventin
docker compose -f compose.local.yml --env-file .env.deploy exec -T db \
  createdb -U eventin eventin
docker compose -f compose.local.yml --env-file .env.deploy exec -T db \
  pg_restore -U eventin -d eventin --no-owner --exit-on-error < backups/eventin-YYYYMMDD-HHMMSS.dump
```

4. Nyalakan kembali layanan `app` dengan `up -d --build app` (bukan `start app` atau `up -d app`, karena `compose.local.yml` memakai image `eventin:local` bernama tetap sehingga image versi tujuan harus dibangun ulang bila sedang mundur versi) dan periksa kesehatan:

```sh
docker compose -f compose.local.yml --env-file .env.deploy up -d --build app
curl -fsS http://127.0.0.1:18081/health
```

### 5.3 Verifikasi pasca-pemulihan

Cocokkan jumlah data inti terhadap catatan sebelum pencadangan (sesuai kriteria penerimaan [v1.0](fitur.md#v10)):

```sh
docker compose -f compose.local.yml --env-file .env.deploy exec -T db \
  psql -U eventin -d eventin -c "
    SELECT 'events' AS tabel, COUNT(*) FROM events
    UNION ALL SELECT 'registrations', COUNT(*) FROM registrations
    UNION ALL SELECT 'tickets', COUNT(*) FROM tickets
    UNION ALL SELECT 'checkins_total', COUNT(*) FROM checkins
    UNION ALL SELECT 'checkins_aktif', COUNT(*) FROM checkins WHERE status <> 'undone';
  "
```

> **Catatan `checkins` berstatus `undone`.** Saat panitia membatalkan/mengoreksi check-in, baris di tabel `checkins` tidak dihapus melainkan ditandai `status = 'undone'` untuk menjaga jejak audit. Karena itu, `checkins_total` dapat lebih besar daripada angka kehadiran aktif (`checkins_aktif`) yang ditampilkan pada dashboard, laporan, validasi RSVP, maupun pemulihan tiket.

Pastikan tidak ada error migrasi pada log `app` dan halaman dashboard menampilkan angka tiket serta kehadiran yang sesuai.

### 5.4 Pencadangan dan pemulihan volume `uploads` (terpisah dari DB)

Berkas poster/banner acara dan unggahan statis tidak disimpan di dalam PostgreSQL, melainkan pada volume Docker `uploads` (`/app/uploads` sesuai `compose.local.yml`). Cadangkan volume ini secara terpisah bersamaan dengan jadwal `pg_dump`.

Membuat arsip cadangan volume `uploads`:

```sh
mkdir -p backups
UPLOADS_BACKUP="backups/eventin-uploads-$(date +%Y%m%d-%H%M%S).tar.gz"

docker run --rm \
  -v eventin-local_uploads:/data:ro \
  -v "$PWD/backups:/backup" \
  alpine:3.20 tar -czf "/backup/$(basename "$UPLOADS_BACKUP")" -C /data .

ls -lh "$UPLOADS_BACKUP"
```

> Sesuaikan nama volume (`eventin-local_uploads`) dengan hasil `docker volume ls | grep uploads` jika menggunakan nama proyek Compose yang berbeda.

Memulihkan arsip volume `uploads`:

```sh
docker compose -f compose.local.yml --env-file .env.deploy stop app

docker run --rm \
  -v eventin-local_uploads:/data \
  -v "$PWD/backups:/backup:ro" \
  alpine:3.20 sh -c "rm -rf /data/* && tar -xzf /backup/eventin-uploads-YYYYMMDD-HHMMSS.tar.gz -C /data"

docker compose -f compose.local.yml --env-file .env.deploy up -d --build app
```

### 5.5 Pencadangan dan rotasi kunci (`TICKET_ENCRYPTION_KEY` & `APP_SECRET`)

Eventin mengenkripsi kredensial tiket (`tickets.token` dan `tickets.code`) saat disimpan (at rest) dengan AES-256-GCM berawalan `enc:v1:`:

- `TICKET_ENCRYPTION_KEY`: kunci enkripsi khusus kredensial tiket (base64/hex 32 byte). **Disarankan diisi terpisah** pada lingkungan produksi.
- `APP_SECRET`: kunci penandatanganan sesi/token Authula. Jika `TICKET_ENCRYPTION_KEY` dikosongkan, Eventin menurunkan kunci enkripsi tiket dari `APP_SECRET` menggunakan HKDF-SHA256.

> **Peringatan.** Cadangkan `.env.deploy` (minimal nilai `TICKET_ENCRYPTION_KEY` dan `APP_SECRET`) di pengelola rahasia/brankas terenkripsi yang **terpisah** dari cadangan database. Jika kunci hilang atau berubah tanpa migrasi ulang, kredensial tiket berawalan `enc:v1:` yang sudah tersimpan tidak dapat didekripsi (berdampak pada kirim ulang email, ekspor PDF/ZIP QR massal). Pemindaian QR/kode yang sudah dimiliki peserta tetap dapat diverifikasi menggunakan hash SHA-256 (`token_hash`/`code_hash`), kecuali jika kunci penulisan baru berbeda.

#### Prosedur rotasi kunci

**A. Rotasi `APP_SECRET` (tanpa mengganti `TICKET_ENCRYPTION_KEY`)**
1. Pastikan `TICKET_ENCRYPTION_KEY` sudah diisi eksplisit dan tidak bergantung pada fallback `APP_SECRET`.
2. Buat nilai `APP_SECRET` baru: `openssl rand -hex 32`.
3. Perbarui `APP_SECRET` di `.env.deploy`, lalu jalankan ulang container: `docker compose -f compose.local.yml --env-file .env.deploy up -d app`.
4. Seluruh sesi login aktif akan berakhir dan pengguna perlu masuk kembali; kredensial tiket terenkripsi tetap dapat dibaca.

**B. Rotasi `TICKET_ENCRYPTION_KEY` (atau memisahkan dari `APP_SECRET`)**
1. Jadwalkan jendela pemeliharaan singkat dan buat cadangan penuh database (Bagian 5.1) serta catat kunci lama di brankas terenkripsi.
2. Buat kunci baru 32 byte (`openssl rand -base64 32`).
3. Karena kode saat ini belum mendukung daftar multi-kunci aktif secara bersamaan untuk `Decrypt`, jalankan skrip migrasi satu kali yang mendekripsi kolom `tickets.token` dan `tickets.code` berawalan `enc:v1:` dengan kunci lama lalu mengenkripsi ulang dengan kunci baru dalam satu transaksi database.
4. Perbarui `TICKET_ENCRYPTION_KEY` di `.env.deploy` dengan kunci baru dan restart container `app`.
5. Verifikasi pasca-rotasi dengan mengunduh satu PDF tiket peserta lama dan menguji kirim ulang tiket uji. Simpan kunci lama secara aman hingga cadangan lama kedaluwarsa.

## 6. Pembaruan Versi

Ikuti urutan berikut setiap kali menaikkan versi Eventin:

1. **Baca catatan rilis.** Tinjau [CHANGELOG.md](../CHANGELOG.md) untuk perubahan migrasi database, variabel environment baru, atau langkah khusus.
2. **Cadangkan database.** Buat cadangan PostgreSQL terbaru (Bagian 5.1) dan cadangkan direktori `UPLOAD_DIR` bila ada perubahan besar.
3. **Ambil kode versi baru.**

```sh
git fetch --tags
git checkout <tag-atau-branch-rilis>
```

4. **Perbarui environment.** Bandingkan `.env.deploy` dengan [server/.env.example](../server/.env.example) bila ada variabel baru. Pastikan `SEED_ON_BOOT=false` untuk instalasi yang sudah berjalan.
5. **Bangun ulang dan jalankan.** Dengan `MIGRATE_ON_BOOT=true`, migrasi baru akan diterapkan otomatis saat container `app` menyala:

```sh
docker compose -f compose.local.yml --env-file .env.deploy up -d --build
```

6. **Smoke test.**
   - Periksa `GET /health`.
   - Buka landing page `/` dan satu halaman acara `/e/{slug}`.
   - Login admin di `/admin`, buka daftar peserta, dan uji satu pemindaian check-in atau verifikasi riwayat scan.
   - Cek log container: `docker compose -f compose.local.yml --env-file .env.deploy logs --tail=100 app`.
7. **Rollback bila gagal.** Image lama dengan `MIGRATE_ON_BOOT=true` akan gagal start apabila database sudah memuat migrasi yang tidak dikenalnya. Untuk migrasi yang hanya menambah struktur dan aman bagi versi lama, jalankan image lama dengan `MIGRATE_ON_BOOT=false`. Untuk migrasi yang mengubah atau menghapus struktur, hentikan `app`, checkout tag versi sebelumnya **lebih dulu** (atau turunkan `EVENTIN_VERSION` pada `compose.release.yml`), lalu pulihkan cadangan database sesuai Bagian 5.2 (yang diakhiri `up -d --build app` untuk `compose.local.yml`, atau `up -d app` pada `compose.release.yml`). Jangan memakai `start app` atau `up -d app` tanpa `--build` pada `compose.local.yml`, karena image `eventin:local` versi baru akan menyala dan menerapkan ulang migrasi baru.

## 7. Catatan Persiapan Build APK Android (Target v0.7)

Fitur APK Android ringan dan check-in offline dijadwalkan pada [v0.7](fitur.md#v07) dan **belum tersedia** pada branch saat ini. Catatan berikut merangkum arsitektur dan kesiapan teknis sebelum memulai build APK:

- **Tumpukan teknologi.** Gunakan **Tauri 2** yang mengemas entry point Vite khusus petugas dengan memanfaatkan ulang komponen React web (login, pemilih acara, kamera QR, dan input manual) serta kontrak API `/api/v1` yang sama.
- **Konfigurasi endpoint & jaringan.** Aplikasi petugas perlu menerima konfigurasi alamat API berbasis HTTPS (atau server lokal di jaringan Wi-Fi yang sama ketika akses internet terbatas). Pastikan `CORS_ALLOWED_ORIGINS` mengizinkan origin WebView Tauri dan `AUTH_BASE_URL` sesuai.
- **Kamera & fallback.** Pisahkan komponen pembaca kamera dari komponen hasil scan agar mudah diuji dengan izin kamera ditolak dan fallback kode manual / pemindai USB-Bluetooth.
- **Mode offline & sinkronisasi.** Siapkan penyimpanan lokal persisten untuk antrean scan offline, status sementara (*pending*), dan mekanisme sinkronisasi otomatis dengan `X-Idempotency-Key` ketika koneksi pulih. Server tetap menjadi sumber kebenaran tunggal untuk menyelesaikan konflik dua perangkat yang memindai QR yang sama saat offline.
- **Metrik uji rilis APK.** Saat pipeline Tauri sudah ditambahkan, ukur:
  1. Ukuran APK rilis per ABI (`arm64-v8a`, `armeabi-v7a`).
  2. Waktu buka kamera dari tombol pemindai.
  3. Kecepatan deteksi QR pada perangkat Android kelas bawah.
  4. Konsistensi antrean setelah aplikasi ditutup paksa dan dibuka kembali dalam kondisi offline.
