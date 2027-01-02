# Panduan Instalasi Vendor (Image Rilis Publik)

Dokumen ini menjelaskan cara memasang, memperbarui, mencadangkan, dan memulihkan instalasi mandiri Eventin menggunakan image rilis publik `ghcr.io/mahdyarief/eventin` tanpa melakukan fork atau membangun kode sumber.

## Prinsip

- **Satu instalasi untuk satu penyelenggara.** Setiap vendor menjalankan container, database, volume unggahan, domain, rahasia, dan kredensial sendiri.
- **Image yang sama untuk semua vendor.** Image rilis bersifat publik di `ghcr.io` (tidak memerlukan token baca GitHub). Tidak ada secret, berkas `.env`, dump database, atau data contoh sensitif di dalam image.
- **Tidak ada tag `latest`.** Selalu pin `EVENTIN_VERSION` ke versi semver tertentu (misalnya `1.2.3`).
- **Status dan versi.** Endpoint `/health` hanya mengembalikan status kesehatan layanan; versi dan commit build (`buildinfo`) dicatat di log startup (`build info`) dan akan diekspos lewat endpoint terautentikasi pada rilis berikutnya.

## 1. Instalasi Baru

### Prasyarat

- Docker Engine dan Docker Compose v2 (`docker compose`).
- Domain publik dengan reverse proxy HTTPS (Caddy, Nginx, atau Cloudflare Tunnel).
- Akun Resend dengan domain pengirim terverifikasi.

### Siapkan berkas

Salin [compose.release.yml](../compose.release.yml) dan [.env.deploy.example](../.env.deploy.example) ke direktori kerja di server vendor (satu direktori per instalasi):

```sh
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
| Wajib | `FROM_ADDRESS` | Alamat pengirim email dari domain terverifikasi di Resend. |
| Wajib | `RESEND_API_KEY` | Kunci API Resend (server menolak nilai kosong). |
| Saat pertama kali | `SEED_ON_BOOT=true` | Jalankan seeder dan pembuatan admin pertama saat boot. |
| Saat pertama kali | `SUPER_USER` | Format `email:kata_sandi` dengan kata sandi 12–128 karakter. |
| Sangat disarankan | `TICKET_ENCRYPTION_KEY` | Kunci AES-256 terpisah untuk enkripsi kredensial tiket (`openssl rand -base64 32`). |
| Sangat disarankan | `TRUSTED_PROXIES` | IP/CIDR reverse proxy (dipisah koma) agar pembatasan laju membaca IP klien asli. |
| Opsional | `EVENTIN_PORT` | Port loopback di host (bawaan `8080`). |
| Opsional | `MIGRATE_ON_BOOT` | Bawaan `true`; ubah ke `false` hanya saat mundur ke image lama. |
| Opsional | `CORS_ALLOWED_ORIGINS` | Origin browser lintas-situs yang diizinkan (kosong = same-origin saja). |
| Opsional | `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Harus diisi berpasangan bila mengaktifkan login Google. |
| Opsional | `SENTRY_DSN` | DSN Sentry untuk pelaporan panic. |

### Jalankan instalasi

1. Isi `.env.deploy` (termasuk `SEED_ON_BOOT=true` dan `SUPER_USER=admin@domain-anda.id:KataSandiKuat123!`).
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
5. **Matikan seeder bootstrap.** Ubah `SEED_ON_BOOT=false` dan kosongkan `SUPER_USER` di `.env.deploy`, lalu terapkan ulang:

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy up -d app
```

> Bila `SEED_ON_BOOT=true` dibiarkan aktif, kata sandi admin akan direset ke nilai `SUPER_USER` setiap kali container dimulai ulang.

6. Buka **Pengaturan** (`/settings`) di panel admin untuk mengisi nama aplikasi, nama penyelenggara, deskripsi, dan kontak. Beranda bawaan sudah siap tampil sejak awal.

### Menjalankan beberapa instalasi di satu mesin

`compose.release.yml` tidak menetapkan `name` tetap. Gunakan nama proyek Compose (`-p`) dan `EVENTIN_PORT` yang berbeda untuk setiap vendor agar container, jaringan, dan volume (`data` serta `uploads`) terpisah penuh:

```sh
docker compose -p vendor-a -f compose.release.yml --env-file .env.vendor-a up -d
docker compose -p vendor-b -f compose.release.yml --env-file .env.vendor-b up -d
```

### Cloudflare Tunnel (opsional)

Jika tidak memakai Caddy/Nginx, siapkan `.env.tunnel` berisi `TUNNEL_TOKEN=...`, lalu jalankan dengan `--profile tunnel`:

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy --profile tunnel up -d
```

## 2. Pembaruan Versi

1. Baca [CHANGELOG.md](../CHANGELOG.md) untuk melihat perubahan migrasi, variabel baru, atau langkah khusus.
2. Cadangkan database dan volume `uploads` (lihat Bagian 3).
3. Pastikan `SEED_ON_BOOT=false` di `.env.deploy`.
4. Ganti `EVENTIN_VERSION` di `.env.deploy` ke versi semver baru.
5. Tarik image baru dan jalankan ulang:

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy pull app
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy up -d app
```

6. Periksa `GET /health`, beranda `/`, login admin, serta log container:

```sh
docker compose -p eventin-vendor -f compose.release.yml logs --tail=100 app
```

### Mundur ke image lama

Migrasi database berjalan maju saat boot. Image lama dengan `MIGRATE_ON_BOOT=true` **gagal start** apabila database sudah memuat versi migrasi yang tidak dikenalnya.

- Jika rilis baru **hanya menambah** kolom/tabel yang kompatibel ke belakang: ubah `EVENTIN_VERSION` ke versi sebelumnya, set `MIGRATE_ON_BOOT=false`, lalu jalankan ulang `up -d app`.
- Jika rilis baru mengubah atau menghapus struktur yang dipakai versi lama: hentikan `app`, pulihkan cadangan database dari sebelum pembaruan, kembalikan `EVENTIN_VERSION`, lalu jalankan ulang `up -d app`.

## 3. Pencadangan dan Pemulihan

### Cadangkan PostgreSQL dan volume `uploads`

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

Selalu uji pemulihan di database terpisah terlebih dahulu.

```sh
docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy stop app

docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy exec -T db \
  pg_restore -U eventin -d eventin --clean --if-exists --no-owner < backups/eventin-YYYYMMDD-HHMMSS.dump

docker run --rm \
  -v eventin-vendor_uploads:/data \
  -v "$PWD/backups:/backup:ro" \
  alpine:3.20 sh -c "rm -rf /data/* && tar -xzf /backup/eventin-uploads-YYYYMMDD-HHMMSS.tar.gz -C /data"

docker compose -p eventin-vendor -f compose.release.yml --env-file .env.deploy start app
```

## 4. Catatan Rilis untuk Pemilik Repositori

Workflow [.github/workflows/release.yml](../.github/workflows/release.yml) berjalan saat tag semver `vX.Y.Z` didorong:

1. Menjalankan seluruh pemeriksaan CI (`make build`, `make check`, dan tes integrasi PostgreSQL 18).
2. Membangun image multi-arsitektur (`linux/amd64`, `linux/arm64`) dengan `APP_VERSION=X.Y.Z` dan `APP_COMMIT=<sha>`.
3. Mendorong **hanya** tag versi `ghcr.io/<owner>/<repo>:X.Y.Z` (tanpa tag `latest`).

Setelah publikasi pertama, paket GHCR yang tertaut ke repositori hanya mewarisi hak akses dan **bukan** visibilitas. Pemilik repositori perlu mengubah visibilitas paket `eventin` menjadi **Public** satu kali di pengaturan GitHub Packages agar vendor dapat menarik image tanpa token.
