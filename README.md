# Eventin

Eventin adalah proyek open source untuk mengelola pendaftaran dan kehadiran kajian, tabligh akbar, dan kegiatan masjid. Target awalnya satu penyelenggara dengan beberapa acara gratis. Jamaah cukup membuka tautan, mendaftar, lalu menunjukkan QR di pintu masuk.

**Satu instalasi untuk satu penyelenggara.** Halaman utama menampilkan profil dan agenda publik. Panitia mengelola semua acara lewat satu dashboard dan memberi akses petugas per acara.

## Alur penggunaan

1. Buka `/admin` sebagai pengelola atau panitia. Di `/dashboard`, buat acara, isi lokasi dan periode pendaftaran, tetapkan kuota, lalu terbitkan.
2. Bagikan `/e/{slug}` atau arahkan jamaah ke `/`. Pendaftaran tanpa akun menghasilkan QR dan kode manual. Simpan tiket di ponsel. Pengiriman salinan dan pemulihan tiket memerlukan Resend.
3. Tugaskan akun petugas yang sudah terdaftar melalui alamat emailnya. Di lokasi, buka dashboard dan pilih acara. Pemindai kamera memerlukan HTTPS atau localhost serta browser dengan dukungan BarcodeDetector untuk QR. Gunakan kode manual bila kamera tidak tersedia.
4. Pengelola dapat memeriksa kehadiran dan mengunduh CSV. Check-in membutuhkan koneksi ke server. APK dan mode offline masih dalam roadmap.

## Akun member

Jamaah masuk lewat `/sign-in` dan membuka `/member` untuk melihat tiket serta riwayat kehadiran. Tiket tamu dengan email yang sama akan ditautkan setelah verifikasi email. Untuk mengganti QR, konfirmasi penerbitan ulang di halaman member. Kode sebelumnya langsung kedaluwarsa.

Formulir pendaftaran akun tersedia ketika `RESEND_API_KEY` dan alamat pengirim `FROM_ADDRESS` dikonfigurasi untuk email verifikasi. Pada deployment lokal, isi kedua nilai di `.env.deploy` dan buat ulang container app. Registrasi acara tetap tersedia untuk tamu.

Akun petugas yang ditugaskan ke acara bisa memakai portal member dan panel panitia. Super admin memakai `/admin`. Hak pengelolaan diperiksa kembali oleh server untuk setiap acara.

## Identitas landing page

Masuk dengan akun super admin dan buka **Pengaturan** di `/settings`. Isi nama aplikasi, nama penyelenggara, deskripsi, dan kontak publik. Klik **Simpan perubahan**. Eventin menyimpan satu profil di PostgreSQL untuk semua acara. Muat ulang halaman publik untuk melihat perubahan tanpa build atau deploy ulang.

Instalasi yang sudah memakai variabel Vite akan melihat nilai lama sebagai isian awal. Setelah profil pertama disimpan, data PostgreSQL berlaku termasuk saat deskripsi atau kontak dikosongkan.

Kontak dapat berupa email, nomor telepon atau URL HTTPS. Gunakan `AUTH_BASE_URL` yang mengarah ke origin publik tempat API dan web disajikan agar tautan tiket membuka situs yang tepat. Judul tautan halaman publik memakai nama aplikasi (`app_name`) dari **Pengaturan** (atau judul SEO yang diterbitkan pada `/` dan `/embed/agenda`). Tema warna dan SEO juga dapat diubah melalui agent AI lewat `/mcp` dan dipulihkan dari **Pengaturan › Riwayat tampilan** — lihat [panduan Agent AI & MCP](docs/agent-mcp.md). Gambar masjid di `web/public/mosque.webp` merupakan ilustrasi buatan AI. Ganti atau matikan lewat **Pengaturan › Gambar beranda**, tanpa mengubah kode.

- [Panduan Agent AI & MCP (kunci API, tema, SEO, pratinjau, dan pemulihan)](docs/agent-mcp.md)
- [Roadmap Eventin v0.1–v1.0, prioritas, kriteria penerimaan dan tujuh repo referensi](docs/fitur.md)
- [Rancangan API, transaksi PostgreSQL, dan pengujian](docs/arsitektur.md)
- [Panduan instalasi vendor (Docker release image)](docs/instalasi-vendor.md)
- [Panduan kontribusi](CONTRIBUTING.md) · [Server](server/README.md) · [Web](web/README.md)

## Menjalankan proyek

Gunakan Go 1.27.2+, Node.js 22 dengan Corepack, pnpm 11.10.0 dan PostgreSQL 18. Perintah berikut memakai Docker Compose untuk PostgreSQL lokal di port 5432.

```sh
make install
make db-up
cp server/.env.example server/.env
cp web/.env.example web/.env
```

Isi `server/.env` sebelum menjalankan API.

1. Buat `APP_SECRET` dengan `openssl rand -hex 32`. Isi `RESEND_API_KEY` dan `FROM_ADDRESS` untuk layanan email Authula.
2. Isi `SUPER_USER` dengan format `email:password` menggunakan kata sandi 12–128 karakter. Aktifkan `SEED_ON_BOOT=true` pada proses pertama. Setelah akun dibuat, kembalikan ke `false`.
3. Jalankan `make dev`. Buka [web lokal](http://localhost:3000) dan periksa [kesehatan API](http://localhost:8080/health). Vite meneruskan permintaan API ke Go.

## Build dan pengujian

```sh
make build
make check
```

Jalankan build lebih dahulu karena tes server membaca aset React yang disematkan. Hasil utamanya `server/bin/api` yang melayani web dan API dalam satu proses. PostgreSQL berjalan terpisah. Tes integrasi memakai database khusus yang dapat dikosongkan. CI menjalankan seluruh tes integrasi lewat `make test-integration`, termasuk paket pada perintah di [petunjuk tes](server/README.md#checks).

## Data prototipe lokal (opsional)

Untuk mengisi database **non-produksi** dengan data sintetis lengkap lintas seluruh fitur (migrasi `000001`–`000030`), gunakan:

```sh
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f scripts/seed-prototype.sql
```

Skrip bersifat idempoten dan memakai UUID deterministik tersendiri sehingga tidak berbenturan dengan `scripts/seed-demo.sql`. Jangan jalankan di database produksi.

## Asal proyek dan lisensi

Eventin berawal dari [Govi Starter Kit](https://github.com/mahdyarief/govi-starter-kit/tree/9ec1944c9beddd4af9f33fb92a31622ddcaec52b) dengan Go Fiber v3, Authula, PostgreSQL 18, React 19, Vite dan TanStack. Proyek ini memakai [lisensi MIT](LICENSE). Tujuh proyek referensi tercantum sebagai sumber desain fitur dan memiliki lisensi masing-masing.

## Layout

| Path | What lives there |
| --- | --- |
| `server/cmd/api` | HTTP entry point, routes, Authula wiring |
| `server/cmd/migrate` | Migration and seeder CLI |
| `server/internal` | Config, handlers, repositories, middlewares, models, DTOs |
| `server/migrations` | Versioned SQL migrations |
| `server/internal/web` | `go:embed` SPA bundle plus its fallback handler |
| `web/src/routes` | File-based TanStack Router routes |
| `web/src/components` | Layout, UI primitives, and feature blocks |
| `web/src/lib/api` | Models, DTOs, services, and TanStack Query options |

## API contract

Everything lives under `/api/v1`. Authula keeps its native response shapes
(no `{data}` envelope); the application's own endpoints answer with
`{data, metadata?, message?}`.

| Method | Path | Notes |
| --- | --- | --- |
| `POST` | `/api/v1/auth/email-password/sign-in` | Returns `{user, session, access_token, refresh_token, expires_at, expires_in}` |
| `POST` | `/api/v1/auth/token/refresh` | Returns `{access_token, refresh_token}` |
| `POST` | `/api/v1/auth/sign-out` | Ends the session |
| `GET` | `/api/v1/me/tickets` | Tiket dan kehadiran pemilik email terverifikasi |
| `POST` | `/api/v1/me/tickets/{slug}/replace` | Ganti QR tiket aktif milik sendiri |
| `GET` | `/api/v1/me` | `{data}` envelope; the app role lives here, not in Authula |
| `POST`, `DELETE` | `/api/v1/organizer/logo`, `/api/v1/organizer/icon` | Logo dan ikon situs (multipart `file`; izin sama dengan `PUT /api/v1/organizer`) |
| `POST`, `PUT`, `DELETE` | `/api/v1/organizer/hero` | Gambar beranda: unggah (multipart `file`), sembunyikan (`{"hidden": true}`), kembali ke bawaan. Izinnya sama |
| `GET`, `PUT` | `/api/v1/organizer` | Profil publik (`PUT` menerima sesi dengan `settings.manage` atau `storefront.publish`, atau kunci API dengan `storefront.publish`) |
| `GET` | `/api/v1/installation` | Versi, commit, skema storefront, kemampuan, dan scope pemanggil |
| `GET`, `POST`, `DELETE` | `/api/v1/admin/api-keys` | Kelola kunci API untuk integrasi MCP (`settings.manage`) |
| `GET`, `PATCH`, `DELETE`, `POST` | `/api/v1/storefront/*` | Konfigurasi, draf, terbit, rollback, riwayat, ekspor/impor, dan pratinjau tampilan |
| `ALL` | `/mcp` | Endpoint MCP (Streamable HTTP, khusus header `X-API-Key`). Lihat [docs/agent-mcp.md](docs/agent-mcp.md). |
| `GET` | `/api/v1/events`, `/api/v1/events/{slug}` | Agenda dan detail publik |
| `POST` | `/api/v1/events/{slug}/registrations` | Pendaftaran dan tiket QR |
| `POST` | `/api/v1/events/{slug}/ticket-requests`, `ticket-replacements`, `ticket-preview` | Pemulihan atau tampilan tiket |
| `GET` | `/api/v1/manage/events` | Acara sesuai hak petugas |
| `POST`, `PATCH` | `/api/v1/events`, `/api/v1/events/{id}` | Buat atau perbarui acara |
| `PUT` | `/api/v1/events/{id}/staff` | Tetapkan petugas berdasarkan email |
| `POST` | `/api/v1/events/{id}/checkins` | Validasi QR atau kode dengan X-Idempotency-Key |
| `GET` | `/api/v1/events/{id}/summary`, `attendees.csv` | Rekap dan ekspor |
| `GET` | `/api/v1/categories` | Public list |
| `POST` `PUT` `DELETE` | `/api/v1/categories` | Super user only, idempotency guarded |

Roles are `super_user` and `user`, stored in the `users` mirror table. The
frontend reads them from `GET /api/v1/me`, because Authula does not know about
application roles.
