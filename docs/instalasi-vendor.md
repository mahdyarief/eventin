# Panduan Instalasi Vendor (Image Rilis Publik)

Dokumen ini menjelaskan cara memasang, memperbarui, mencadangkan, dan memulihkan instalasi mandiri Eventin menggunakan image rilis publik `ghcr.io/mahdyarief/eventin` tanpa melakukan fork atau membangun kode sumber.

## Prinsip

- **Satu instalasi untuk satu penyelenggara.** Setiap vendor menjalankan container, database, volume unggahan, domain, rahasia, dan kredensial sendiri.
- **Image yang sama untuk semua vendor.** Image rilis bersifat publik di `ghcr.io` (tidak memerlukan token baca GitHub). Tidak ada secret, berkas `.env`, dump database, atau data contoh sensitif di dalam image.
- **Tidak ada tag `latest`.** Selalu pin `EVENTIN_VERSION` ke versi semver tertentu (misalnya `1.2.3`).
- **Status dan versi.** Endpoint `/health` hanya mengembalikan status kesehatan layanan. Versi dan commit build (`buildinfo`) dicatat di log startup (`build info`) dan diekspos melalui `GET /api/v1/installation` bagi pengguna yang sudah masuk atau kunci API yang sah (bersama `storefront_schema_version`, `capabilities`, `scopes`, dan `key_expires_at`).

## 1. Instalasi Baru

### Prasyarat

- Docker Engine dan Docker Compose v2 (`docker compose`).
- RAM minimal 1 GB untuk aplikasi dan PostgreSQL; 2 GB disarankan. Memori aplikasi sendiri memuncak sekitar 440 MB saat 12 gambar besar diunggah bersamaan.
- Domain publik dengan reverse proxy HTTPS (Caddy, Nginx, atau Cloudflare Tunnel).
- Akun Resend dengan domain pengirim terverifikasi.

### Siapkan berkas

Unduh `compose.release.yml` dan `.env.deploy.example` dari tag rilis yang akan dipasang ke direktori kerja khusus instalasi tersebut (satu direktori per instalasi):

```sh
EVENTIN_TAG=v1.2.3 # ganti dengan tag rilis terbaru
curl -fsSLO "https://raw.githubusercontent.com/mahdyarief/eventin/${EVENTIN_TAG}/compose.release.yml"
curl -fsSLO "https://raw.githubusercontent.com/mahdyarief/eventin/${EVENTIN_TAG}/.env.deploy.example"
cp .env.deploy.example .env.deploy
chmod 600 .env.deploy
```

### Variabel environment

| Kelompok | Variabel | Keterangan |
| --- | --- | --- |
| Wajib | `EVENTIN_VERSION` | Versi semver image rilis tanpa awalan `v` (contoh: `1.2.3`). |
| Wajib | `POSTGRES_PASSWORD` | Kata sandi PostgreSQL berbentuk heksadesimal agar aman di dalam URL `DB_DSN` (`openssl rand -hex 32`). |
| Wajib | `APP_SECRET` | Rahasia penandatanganan sesi minimal 32 karakter (`openssl rand -hex 32`). |
| Wajib | `AUTH_BASE_URL` | Origin publik aplikasi tanpa garis miring di akhir (contoh: `https://acara.contoh.id`). |
| Wajib | `FROM_ADDRESS` | Alamat pengirim email dari domain terverifikasi di Resend. Nama pengirim mengikuti nama aplikasi di Pengaturan. |
| Wajib | `RESEND_API_KEY` | Kunci API Resend (server menolak nilai kosong). |
| Saat pertama kali | `SEED_ON_BOOT=true` | Jalankan seeder dan pembuatan admin pertama saat boot. |
| Saat pertama kali | `SUPER_USER` | Format `email:kata_sandi` (12–128 karakter). Bila sandi memuat `$`, apit nilai dengan kutip tunggal di `.env.deploy` agar tidak diinterpolasi Compose, atau buat dengan `openssl rand -hex 16`. |
| Sangat disarankan | `TICKET_ENCRYPTION_KEY` | Kunci AES-256 terpisah untuk enkripsi kredensial tiket (`openssl rand -base64 32`). |
| Sangat disarankan | `TRUSTED_PROXIES` | IP/CIDR yang dilihat container `app`, **bukan `127.0.0.1`**. Jaringan proyek baru terbentuk setelah `up -d` pertama, dan nilainya bisa berubah bila jaringan dibuat ulang. Untuk Caddy/Nginx di host, isi gateway jaringan Docker proyek (`docker network inspect <proyek>_default -f '{{(index .IPAM.Config 0).Gateway}}'`). Untuk `--profile tunnel`, isi subnet proyek (`'{{(index .IPAM.Config 0).Subnet}}'`). |
| Opsional | `EVENTIN_PORT` | Port loopback di host (bawaan `8080`). |
| Opsional | `MIGRATE_ON_BOOT` | Bawaan `true`; ubah ke `false` hanya saat mundur ke image lama. |
| Opsional | `CORS_ALLOWED_ORIGINS` | Origin browser lintas-situs yang diizinkan (kosong = same-origin saja). |
| Opsional | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Harus diisi berpasangan bila mengaktifkan login Google. |
| Opsional | `SENTRY_DSN` | DSN Sentry untuk pelaporan panic. |

### Jalankan instalasi

1. Isi `.env.deploy` (termasuk `SEED_ON_BOOT=true` dan `SUPER_USER='admin@domain-anda.id:<kata-sandi-anda>'`; buat sandi acak aman dengan `openssl rand -hex 16`).
2. Tarik image dan jalankan container:

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy pull
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy up -d
```

Migrasi database berjalan otomatis saat aplikasi menyala.

3. Pastikan layanan sehat:

```sh
curl -fsS http://127.0.0.1:8080/health
```

4. Masuk sebagai admin pertama melalui browser.
5. **Matikan seeder bootstrap dan atur `TRUSTED_PROXIES`.** Ubah `SEED_ON_BOOT=false` dan kosongkan `SUPER_USER` di `.env.deploy`. Karena jaringan proyek baru ada setelah `up -d` pertama, baca gateway (atau subnet untuk mode tunnel) lalu isi `TRUSTED_PROXIES`:

```sh
docker network inspect eventin-vendor_default -f '{{(index .IPAM.Config 0).Gateway}}'
```

Setelah `.env.deploy` diperbarui, terapkan ulang container `app`:

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy up -d app
```

> Bila `SEED_ON_BOOT=true` dibiarkan aktif, kata sandi admin akan direset ke nilai `SUPER_USER` setiap kali container dimulai ulang. Bila jaringan Docker dibuat ulang, periksa kembali nilai `TRUSTED_PROXIES`.

6. Buka **Pengaturan** (`/settings`) di panel admin untuk mengisi nama aplikasi, nama penyelenggara, deskripsi, dan kontak. Setelah identitas tersimpan, unggah logo di bagian **Logo dan ikon**; ikon tab dan layar utama ponsel diturunkan dari logo bila ikon tidak diunggah. Ganti atau matikan ilustrasi masjid bawaan di bagian **Gambar beranda**; pratinjau tautan yang dibagikan ikut berubah. Judul dan teks beranda mengikuti nama penyelenggara dan deskripsi. Agent AI dapat melakukan hal yang sama dengan kunci API ([panduan](agent-mcp.md#logo-ikon-dan-gambar-beranda)). Email memakai nama aplikasi sebagai nama pengirim dan menampilkan logo yang sama; gambarnya diambil dari `AUTH_BASE_URL`, jadi alamat itu harus dapat dibuka dari internet. Beranda bawaan sudah siap tampil sejak awal.

### Menjalankan beberapa instalasi di satu mesin

`compose.release.yml` tidak menetapkan `name` tetap. Gunakan direktori terpisah, nama proyek Compose (`-p`), dan `EVENTIN_PORT` yang berbeda untuk setiap vendor agar container, jaringan, `.env.deploy`, `.env.tunnel`, serta volume (`data` dan `uploads`) terpisah penuh:

```sh
(cd vendor-a && docker compose -p vendor-a -f compose.release.yml --env-file .env.deploy up -d)
(cd vendor-b && docker compose -p vendor-b -f compose.release.yml --env-file .env.deploy up -d)
```

### Cloudflare Tunnel (opsional)

Jika tidak memakai Caddy/Nginx, siapkan berkas wajib `.env.tunnel` di direktori instalasi berisi `TUNNEL_TOKEN=...`, lalu jalankan dengan `--profile tunnel`:

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy --profile tunnel up -d
```

Untuk `TRUSTED_PROXIES` pada mode tunnel, gunakan subnet jaringan proyek (lihat tabel variabel di atas).

## 2. Pembaruan Versi

1. Baca [CHANGELOG.md](../CHANGELOG.md) untuk melihat perubahan migrasi, variabel baru, atau langkah khusus. **Sebelum memperbarui ke rilis storefront & MCP**, perhatikan:
   - Cadangkan database terlebih dahulu sebelum menjalankan migrasi (`000038`–`000039`).
   - **Semua kunci API yang dibuat sebelum pembaruan ini dicabut** oleh migrasi `000038`, termasuk yang punya pemilik. Integrasi yang memakainya akan ditolak dengan HTTP 401 sampai Anda membuat kunci baru lewat **Pengaturan** (`/settings`) dan memasangnya di integrasi tersebut. Panduan agent AI tersedia di [docs/agent-mcp.md](agent-mcp.md).
   - Judul tautan yang dibagikan kini memakai nama aplikasi (`app_name`) dari **Pengaturan**, atau judul SEO yang diterbitkan pada `/` dan `/embed/agenda`. Judul tab browser di kedua halaman itu sama dengan judul dari server.
   - Pembatas laju (termasuk untuk `/mcp` dan storefront) masih disimpan **di memori, per replika**; setiap replika memiliki kuota sendiri bila dijalankan lebih dari satu instance.
2. Periksa apakah `compose.release.yml` atau `.env.deploy.example` berubah pada tag rilis baru, lalu perbarui bila perlu:

```sh
EVENTIN_TAG=v1.2.4 # ganti dengan tag rilis tujuan
curl -fsSLO "https://raw.githubusercontent.com/mahdyarief/eventin/${EVENTIN_TAG}/compose.release.yml"
curl -fsSLO "https://raw.githubusercontent.com/mahdyarief/eventin/${EVENTIN_TAG}/.env.deploy.example"
```

3. Cadangkan database dan volume `uploads` (lihat Bagian 3).
4. Pastikan `SEED_ON_BOOT=false` di `.env.deploy`.
5. Ganti `EVENTIN_VERSION` di `.env.deploy` ke versi semver baru.
6. Tarik image baru dan jalankan ulang:

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy pull app
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy up -d app
```

7. Periksa `GET /health`, beranda `/`, login admin, serta log container:

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy logs --tail=100 app
```

### Mundur ke image lama

Migrasi database berjalan maju saat boot. Image lama dengan `MIGRATE_ON_BOOT=true` **gagal start** apabila database sudah memuat versi migrasi yang tidak dikenalnya.

- Jika rilis baru **hanya menambah** kolom/tabel yang kompatibel ke belakang: ubah `EVENTIN_VERSION` ke versi sebelumnya, set `MIGRATE_ON_BOOT=false`, lalu jalankan ulang `up -d app`.
- Jika rilis baru mengubah atau menghapus struktur yang dipakai versi lama: hentikan `app`, kembalikan `EVENTIN_VERSION` ke versi sebelumnya **lebih dulu**, lalu jalankan prosedur **Pulihkan cadangan** di bawah (yang diakhiri `up -d app`). Jangan memakai `start app` sebelum `EVENTIN_VERSION` dikembalikan, karena container versi baru akan menyala dan menerapkan ulang migrasi barunya.

## 3. Pencadangan dan Pemulihan

### Cadangkan PostgreSQL dan volume `uploads`

Volume `uploads` **wajib** dicadangkan bersama database. Logo, ikon situs, gambar beranda, banner acara, dan materi hanya tersimpan di sana; database hanya menyimpan nama berkasnya. Memulihkan database tanpa volume ini membuat logo dan banner tidak tampil.

```sh
mkdir -p backups
STAMP="$(date +%Y%m%d-%H%M%S)"

docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy exec -T db \
  pg_dump -U eventin -d eventin -Fc > "backups/eventin-${STAMP}.dump"

docker run --rm \
  -v eventin-vendor_uploads:/data:ro \
  -v "$PWD/backups:/backup" \
  alpine:3.20 tar -czf "/backup/eventin-uploads-${STAMP}.tar.gz" -C /data .
```

Ganti `eventin-vendor_uploads` dengan nama volume proyek Anda (`docker volume ls | grep uploads`). Cadangkan pula `.env.deploy` (minimal `APP_SECRET` dan `TICKET_ENCRYPTION_KEY`) di penyimpanan rahasia yang terpisah dari cadangan database.

### Pulihkan cadangan

Selalu uji pemulihan di database terpisah terlebih dahulu. **Jangan** memakai `pg_restore --clean` untuk pemulihan lintas versi, karena objek dari migrasi yang lebih baru tidak ikut terhapus dan membuat pembaruan berikutnya gagal dengan status skema dirty.

1. Sebelum menghapus database, periksa seluruh isi berkas cadangan dengan `pg_restore -f /dev/null` (jangan memakai `--list`, karena hanya membaca daftar isi dan bisa meloloskan berkas yang terpotong):

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy exec -T db \
  pg_restore -f /dev/null < backups/eventin-YYYYMMDD-HHMMSS.dump
```

2. Bila memulihkan ke versi lebih lama, **kembalikan `EVENTIN_VERSION` di `.env.deploy` terlebih dahulu** agar `up -d app` tidak menyalakan ulang image baru dan menerapkan kembali migrasi baru.

3. Hentikan `app`, buat ulang database kosong, pulihkan database dan volume `uploads`, lalu jalankan kembali `app` dengan `up -d app` (bukan `start app`):

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy stop app

docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy exec -T db \
  dropdb -U eventin --force eventin
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy exec -T db \
  createdb -U eventin eventin
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy exec -T db \
  pg_restore -U eventin -d eventin --no-owner --exit-on-error < backups/eventin-YYYYMMDD-HHMMSS.dump

docker run --rm \
  -v eventin-vendor_uploads:/data \
  -v "$PWD/backups:/backup:ro" \
  alpine:3.20 sh -c "rm -rf /data/* && tar -xzf /backup/eventin-uploads-YYYYMMDD-HHMMSS.tar.gz -C /data"

docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy up -d app
```

## 4. Catatan Rilis untuk Pemilik Repositori

Workflow [.github/workflows/release.yml](../.github/workflows/release.yml) berjalan saat tag semver `vX.Y.Z` didorong:

1. Menjalankan seluruh pemeriksaan CI (`make build`, `make check`, dan tes integrasi PostgreSQL 18).
2. Membangun image multi-arsitektur (`linux/amd64`, `linux/arm64`) dengan `APP_VERSION=X.Y.Z` dan `APP_COMMIT=<sha>`.
3. Mendorong **hanya** tag versi `ghcr.io/<owner>/<repo>:X.Y.Z` (tanpa tag `latest`).

Setelah publikasi pertama, paket GHCR yang tertaut ke repositori hanya mewarisi hak akses dan **bukan** visibilitas. Pemilik repositori perlu mengubah visibilitas paket `eventin` menjadi **Public** satu kali di pengaturan GitHub Packages agar vendor dapat menarik image tanpa token.
