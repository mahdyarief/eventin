# Eventin

Eventin adalah proyek open source untuk mengelola pendaftaran dan kehadiran kajian, tabligh akbar, dan kegiatan masjid. Target awalnya satu penyelenggara dengan beberapa acara gratis. Jamaah cukup membuka tautan, mendaftar, lalu menunjukkan QR di pintu masuk.

**Status proyek — tahap fondasi.** Autentikasi panitia, profil, peran dasar, dan contoh pengelolaan kategori sudah tersedia. Registrasi acara, tiket QR, pemindai, dan APK masih dalam rancangan.

- [Prioritas fitur, kriteria penerimaan, dan tujuh referensi](docs/fitur.md)
- [Rancangan API, transaksi PostgreSQL, dan pengujian](docs/arsitektur.md)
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

Jalankan build lebih dahulu karena tes server membaca aset React yang disematkan. Hasil utamanya `server/bin/api` yang melayani web dan API dalam satu proses. PostgreSQL berjalan terpisah. Tes integrasi memakai database khusus yang dapat dikosongkan. Lihat [petunjuk tes](server/README.md#checks).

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
| `GET` | `/api/v1/me` | `{data}` envelope; the app role lives here, not in Authula |
| `GET` | `/api/v1/categories` | Public list |
| `POST` `PUT` `DELETE` | `/api/v1/categories` | Super user only, idempotency guarded |

Roles are `super_user` and `user`, stored in the `users` mirror table. The
frontend reads them from `GET /api/v1/me`, because Authula does not know about
application roles.
