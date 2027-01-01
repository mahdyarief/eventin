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

Seluruh dependensi langsung web di bawah ini diverifikasi langsung menggunakan `pnpm licenses list --json` pada pohon dependensi terpasang (total 367 entri paket/lisensi: `MIT`: 320, `Apache-2.0`: 18, `ISC`: 13, `BSD-2-Clause`: 6, `BSD-3-Clause`: 3, `MPL-2.0`: 2, `Python-2.0`: 1, `CC-BY-4.0`: 1, `Unlicense`: 1, `BlueOak-1.0.0`: 1, `0BSD`: 1). Tidak ditemukan lisensi copyleft kuat (`GPL`/`AGPL`) pada dependensi langsung maupun transitif.

### Dependensi runtime (`dependencies`)

| Paket | Rentang versi | Versi terpasang | Lisensi (SPDX) | Catatan |
| --- | --- | --- | --- | --- |
| `@t3-oss/env-core` | `^0.13.11` | `0.13.11` | `MIT` | Validasi env |
| `@tabler/icons-react` | `^3.49.0` | `3.49.0` | `MIT` | Ikon |
| `@tailwindcss/vite` | `^4.1.18` | `4.3.3` | `MIT` | Integrasi Tailwind Vite |
| `@tanstack/react-devtools` | `0.10.13` | `0.10.13` | `MIT` | Devtools |
| `@tanstack/react-form` | `^1.33.5` | `1.33.5` | `MIT` | Manajemen form |
| `@tanstack/react-query` | `^5.104.5` | `5.104.5` | `MIT` | Data fetching & cache |
| `@tanstack/react-router` | `1.170.45` | `1.170.45` | `MIT` | Routing |
| `@tanstack/react-router-devtools` | `1.167.2` | `1.167.2` | `MIT` | Devtools router |
| `@tanstack/react-table` | `^9.3.1` | `9.3.1` | `MIT` | Tabel data |
| `axios` | `^1.20.0` | `1.20.0` | `MIT` | HTTP client |
| `class-variance-authority` | `^0.7.1` | `0.7.1` | `Apache-2.0` | Varian class CSS (terverifikasi `Apache-2.0`) |
| `clsx` | `^2.1.1` | `2.1.1` | `MIT` | Utilitas className |
| `date-fns` | `^4.4.0` | `4.4.0` | `MIT` | Utilitas tanggal |
| `jsqr` | `1.4.0` | `1.4.0` | `Apache-2.0` | Pemindai QR |
| `lucide-react` | `^1.60.0` | `1.61.0` | `ISC` | Ikon (ekivalen permisif MIT) |
| `next-themes` | `^0.4.6` | `0.4.6` | `MIT` | Tema terang/gelap |
| `nuqs` | `^2.10.2` | `2.10.2` | `MIT` | State URL query |
| `radix-ui` | `^1.8.1` | `1.8.1` | `MIT` | Primitif UI aksesibel |
| `react` | `^19.2.0` | `19.3.1` | `MIT` | Pustaka UI |
| `react-dom` | `^19.2.0` | `19.3.1` | `MIT` | Renderer DOM |
| `react-number-format` | `^5.4.5` | `5.4.5` | `MIT` | Pemformat angka |
| `sonner` | `^2.0.8` | `2.0.8` | `MIT` | Notifikasi toast |
| `tailwind-merge` | `^3.7.0` | `3.7.0` | `MIT` | Penggabungan class Tailwind |
| `tailwindcss` | `^4.1.18` | `4.3.3` | `MIT` | Utilitas CSS |
| `tw-animate-css` | `^1.4.0` | `1.4.0` | `MIT` | Animasi CSS |
| `zod` | `^4.6.7` | `4.6.7` | `MIT` | Validasi skema |

### Dependensi pengembangan (`devDependencies`)

| Paket | Rentang versi | Versi terpasang | Lisensi (SPDX) |
| --- | --- | --- | --- |
| `@eslint/js` | `^9.39.5` | `9.39.5` | `MIT` |
| `@tanstack/devtools-vite` | `0.8.5` | `0.8.5` | `MIT` |
| `@tanstack/react-query-devtools` | `^5.104.5` | `5.104.5` | `MIT` |
| `@tanstack/router-cli` | `^1.132.0` | `1.167.46` | `MIT` |
| `@tanstack/router-plugin` | `1.168.47` | `1.168.47` | `MIT` |
| `@types/node` | `^22.10.2` | `22.20.5` | `MIT` |
| `@types/react` | `^19.2.0` | `19.3.0` | `MIT` |
| `@types/react-dom` | `^19.2.0` | `19.3.0` | `MIT` |
| `@vitejs/plugin-react` | `^6.0.1` | `6.1.2` | `MIT` |
| `eslint` | `^9.39.5` | `9.39.5` | `MIT` |
| `eslint-config-prettier` | `^9.1.2` | `9.1.2` | `MIT` |
| `eslint-plugin-react-hooks` | `^5.2.0` | `5.2.0` | `MIT` |
| `eslint-plugin-react-refresh` | `^0.4.26` | `0.4.26` | `MIT` |
| `globals` | `^15.15.0` | `15.15.0` (transitif: `14.0.0`) | `MIT` |
| `prettier` | `^3.9.10` | `3.9.10` | `MIT` |
| `typescript` | `^6.0.2` | `6.0.3` | `Apache-2.0` |
| `typescript-eslint` | `^8.72.0` | `8.72.0` | `MIT` |
| `vite` | `^8.0.0` | `8.3.5` | `MIT` |

Catatan dependensi transitif non-MIT/ISC/BSD/Apache: `lightningcss` dan `lightningcss-linux-x64-gnu` (`MPL-2.0`, weak copyleft per berkas untuk tooling CSS build), `argparse` (`Python-2.0`), serta `caniuse-lite` (`CC-BY-4.0`, data kompatibilitas browser untuk build). Tidak satu pun diimpor sebagai kode sumber yang dimodifikasi dalam distribusi Eventin.

## Aset visual dan tipografi

| Aset | Lokasi / sumber | Lisensi / atribusi |
| --- | --- | --- |
| `mosque.webp` | `web/public/mosque.webp` | Ilustrasi buatan AI (sebagaimana dicatat di [README.md](../README.md)). Dapat diganti dengan foto penyelenggara masing-masing instalasi. |
| Font `Nunito Sans` | Google Fonts (`web/src/styles.css`) | `OFL-1.1` (SIL Open Font License 1.1). Diimpor via CDN Google Fonts pada runtime. Untuk instalasi luring/air-gapped, pertimbangkan self-hosting file `.woff2` beserta berkas lisensi OFL-1.1. |
| Font `DejaVu Sans` 2.37 (subset Arab) | `server/internal/lib/ticketpdf/DejaVuSans-Arabic.ttf` | `Bitstream-Vera` (permisif; perubahan DejaVu domain publik). Disematkan pada PDF tiket, badge dan sertifikat yang memuat teks Arab. Teks lisensi: `DejaVuSans-Arabic.LICENSE.txt` di folder yang sama. |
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
