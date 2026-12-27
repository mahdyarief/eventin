# Lisensi dan Atribusi Eventin

Dokumen ini mencatat lisensi proyek Eventin, dependensi utama backend (Go) dan frontend (web/npm), aset visual dan font, serta rujukan eksternal yang disebutkan di roadmap.

Tanggal audit: 2026-12-27.

## Lisensi proyek

Eventin dirilis di bawah **MIT License** (lihat [LICENSE](../LICENSE)):

- `Copyright (c) 2026 mahdyarief`
- `Copyright (c) 2026 masb0ymas (gofi and vine templates)`

## Dependensi utama Go (`server/go.mod`)

Lisensi seluruh dependensi langsung Go di bawah ini diverifikasi langsung dari berkas `LICENSE`/`LICENSE.md` di cache modul Go lokal (`/home/dy/go/pkg/mod`).

| Modul | Versi | Lisensi (SPDX) | Hak cipta / sumber |
| --- | --- | --- | --- |
| `github.com/Authula/authula` | `v1.46.0` | `Apache-2.0` | Authula (`LICENSE`) |
| `github.com/getsentry/sentry-go` | `v0.49.0` | `MIT` | Functional Software, Inc. dba Sentry |
| `github.com/gofiber/contrib/v3/sentry` | `v1.1.12` | `MIT` | Fiber |
| `github.com/gofiber/fiber/v3` | `v3.5.0` | `MIT` | Fenny and Contributors |
| `github.com/golang-migrate/migrate/v4` | `v4.20.1` | `MIT` | Matthias Kadenbach |
| `github.com/google/uuid` | `v1.6.0` | `BSD-3-Clause` | Google Inc. |
| `github.com/jackc/pgx/v5` | `v5.11.0` | `MIT` | Jack Christensen |
| `github.com/resend/resend-go/v4` | `v4.3.0` | `MIT` | Derich Pacheco |
| `github.com/skip2/go-qrcode` | `v0.0.0-20200617195104-da1b6568686e` | `MIT` | Tom Harwood |

Seluruh dependensi langsung Go menggunakan lisensi permisif (`MIT`, `BSD-3-Clause`, `Apache-2.0`) yang kompatibel dengan distribusi MIT Eventin. Catatan: jika mendistribusikan ulang biner yang menyertakan `github.com/Authula/authula` (`Apache-2.0`), sertakan pemberitahuan lisensi Apache-2.0 dan berkas `NOTICE` bila ada.

## Dependensi utama web (`web/package.json`)

Pada worktree ini direktori `web/node_modules` tidak terpasang, sehingga tabel berikut mencatat lisensi SPDX standar yang dipublikasikan masing-masing paket. Jalankan pemeriksaan ulang lokal setelah `pnpm install` (mis. dengan `pnpm licenses list`) sebelum mempublikasikan rilis biner/paket final.

### Dependensi runtime (`dependencies`)

| Paket | Rentang versi | Lisensi (SPDX) | Catatan |
| --- | --- | --- | --- |
| `@t3-oss/env-core` | `^0.13.11` | `MIT` | Validasi env |
| `@tabler/icons-react` | `^3.49.0` | `MIT` | Ikon |
| `@tailwindcss/vite` | `^4.1.18` | `MIT` | Integrasi Tailwind Vite |
| `@tanstack/react-devtools` | `0.10.13` | `MIT` | Devtools |
| `@tanstack/react-form` | `^1.33.5` | `MIT` | Manajemen form |
| `@tanstack/react-query` | `^5.104.5` | `MIT` | Data fetching & cache |
| `@tanstack/react-router` | `1.170.45` | `MIT` | Routing |
| `@tanstack/react-router-devtools` | `1.167.2` | `MIT` | Devtools router |
| `@tanstack/react-table` | `^9.3.1` | `MIT` | Tabel data |
| `axios` | `^1.20.0` | `MIT` | HTTP client |
| `class-variance-authority` | `^0.7.1` | `MIT` | Varian class CSS (perlu verifikasi `Apache-2.0` vs `MIT` pada versi terpasang) |
| `clsx` | `^2.1.1` | `MIT` | Utilitas className |
| `date-fns` | `^4.4.0` | `MIT` | Utilitas tanggal |
| `jsqr` | `1.4.0` | `Apache-2.0` | Pemindai QR |
| `lucide-react` | `^1.60.0` | `ISC` | Ikon (ekivalen permisif MIT) |
| `next-themes` | `^0.4.6` | `MIT` | Tema terang/gelap |
| `nuqs` | `^2.10.2` | `MIT` | State URL query |
| `radix-ui` | `^1.8.1` | `MIT` | Primitif UI aksesibel |
| `react` | `^19.2.0` | `MIT` | Pustaka UI |
| `react-dom` | `^19.2.0` | `MIT` | Renderer DOM |
| `react-number-format` | `^5.4.5` | `MIT` | Pemformat angka |
| `sonner` | `^2.0.8` | `MIT` | Notifikasi toast |
| `tailwind-merge` | `^3.7.0` | `MIT` | Penggabungan class Tailwind |
| `tailwindcss` | `^4.1.18` | `MIT` | Utilitas CSS |
| `tw-animate-css` | `^1.4.0` | `MIT` | Animasi CSS |
| `zod` | `^4.6.7` | `MIT` | Validasi skema |

### Dependensi pengembangan (`devDependencies`)

| Paket | Rentang versi | Lisensi (SPDX) |
| --- | --- | --- |
| `@eslint/js` | `^9.39.5` | `MIT` |
| `@tanstack/devtools-vite` | `0.8.5` | `MIT` |
| `@tanstack/react-query-devtools` | `^5.104.5` | `MIT` |
| `@tanstack/router-cli` | `^1.132.0` | `MIT` |
| `@tanstack/router-plugin` | `1.168.47` | `MIT` |
| `@types/node` | `^22.10.2` | `MIT` |
| `@types/react` | `^19.2.0` | `MIT` |
| `@types/react-dom` | `^19.2.0` | `MIT` |
| `@vitejs/plugin-react` | `^6.0.1` | `MIT` |
| `eslint` | `^9.39.5` | `MIT` |
| `eslint-config-prettier` | `^9.1.2` | `MIT` |
| `eslint-plugin-react-hooks` | `^5.2.0` | `MIT` |
| `eslint-plugin-react-refresh` | `^0.4.26` | `MIT` |
| `globals` | `^15.15.0` | `MIT` |
| `prettier` | `^3.9.10` | `MIT` |
| `typescript` | `^6.0.2` | `Apache-2.0` |
| `typescript-eslint` | `^8.72.0` | `MIT` |
| `vite` | `^8.0.0` | `MIT` |

Catatan: `class-variance-authority` pada versi `0.7.x` dirilis di bawah `Apache-2.0` pada beberapa rilis — wajib konfirmasi otomatis melalui `pnpm licenses list` saat `node_modules` tersedia.

## Aset visual dan tipografi

| Aset | Lokasi / sumber | Lisensi / atribusi |
| --- | --- | --- |
| `mosque.webp` | `web/public/mosque.webp` | Ilustrasi buatan AI (sebagaimana dicatat di [README.md](../README.md)). Dapat diganti dengan foto penyelenggara masing-masing instalasi. |
| Font `Nunito Sans` | Google Fonts (`web/src/styles.css`) | `OFL-1.1` (SIL Open Font License 1.1). Diimpor via CDN Google Fonts pada runtime. Untuk instalasi luring/air-gapped, pertimbangkan self-hosting file `.woff2` beserta berkas lisensi OFL-1.1. |
| Template awal | `gofi` dan `vine` oleh `masb0ymas` | `MIT` — tercantum pada [LICENSE](../LICENSE). |

## Catatan proyek referensi (non-dependensi)

Sesuai [docs/fitur.md](fitur.md#peta-referensi), tujuh repositori referensi hanya digunakan sebagai acuan perilaku produk dan **tidak disalin kodenya** ke dalam Eventin:

- `Nexo Events` (`MIT`), `ticket-checkin` (`MIT`), `QRTicketify` (`MIT`)
- `pretixscan-android` (`Apache-2.0`)
- `pretix` (ketentuan per komponen)
- `Hi.Events` (`AGPL` dengan ketentuan atribusi) — jangan menyalin kode ke Eventin MIT.
- `undangan-event` (ketentuan penggunaan dan atribusi khusus; memerlukan izin untuk penggunaan komersial atau lebih dari satu acara) — jangan menyalin kode ke Eventin MIT.

## Verifikasi sebelum rilis

Sebelum mempublikasikan rilis stabil v1.0, jalankan perintah berikut pada lingkungan dengan dependensi terpasang:

```sh
# Verifikasi lisensi paket web setelah pnpm install
cd web && pnpm licenses list --json

# Audit dependensi Go (bila go-licenses terpasang)
cd server && go-licenses report ./...
```
