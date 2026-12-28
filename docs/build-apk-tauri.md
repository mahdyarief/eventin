# Panduan Persiapan Build APK Android (Tauri 2)

Dokumen ini menjelaskan kesiapan repositori, prasyarat toolchain, konfigurasi jaringan, dan langkah build rilis APK Android ringan untuk petugas check-in Eventin menggunakan **Tauri 2**. Untuk gambaran roadmap, lihat [fitur.md — v0.7](fitur.md#v07).

## 1. Status Kesiapan

- **Sudah siap (web, v0.7 fondasi):**
  - Antrean scan offline persisten berbasis `localStorage` dengan `idempotency key` (UUID v4) per scan (`web/src/lib/offline-checkin-queue.ts`).
  - Indikator koneksi online/offline, penanda status sementara (*pending*), dan sinkronisasi otomatis saat koneksi kembali (`web/src/hooks/use-online-status.ts`, `web/src/hooks/use-offline-checkin-queue.ts`).
  - Tampilan konflik beserta keputusan server (nama peserta, waktu check-in di server, gerbang, sesi, dan ID scan lokal) di `web/src/components/events/admin/OfflineCheckInPanel.tsx`.
  - Pemisahan kamera QR (`CameraScanner.tsx`), pemindai USB/Bluetooth (`use-keyboard-wedge.ts`), dan input kode manual.
- **Sudah siap (Tauri):** `web/src-tauri/` (identifier `id.eventin.checkin`, versi `0.7.0`, capability `core:default`) dan workflow CI [`android-apk.yml`](../.github/workflows/android-apk.yml). `frontendDist` sementara memakai hasil `pnpm build` (`web/dist`).
- **Belum diinisialisasi:**
  - Entry point Vite khusus petugas (`dist-staff`) dan ikon aplikasi final (CI membuat ikon placeholder bila `src-tauri/icons/` belum ada).
  - Uji pada perangkat Android fisik, izin kamera native, dan penandatanganan APK rilis.

## 2. Prasyarat Toolchain

Siapkan lingkungan build (tidak diperlukan untuk pengembangan web biasa):

| Komponen | Versi yang disarankan | Catatan |
| --- | --- | --- |
| Node.js & pnpm | Node >= 22, pnpm >= 11 | Sesuai `web/package.json` |
| Rust & Cargo | `rustup` stable terbaru | Wajib untuk kompilasi Tauri 2 |
| Target Android Rust | `aarch64-linux-android`, `armv7-linux-androideabi` | Tambahkan via `rustup target add` |
| JDK | OpenJDK 17 | Dibutuhkan oleh Gradle Android |
| Android SDK & NDK | SDK API 34+, Build-Tools, NDK r26/r27 | Atur `ANDROID_HOME` dan `NDK_HOME` |
| Tauri CLI | `@tauri-apps/cli@^2` | Dipasang sebagai devDependency di `web/` |

Contoh penambahan target Rust:

```sh
rustup target add aarch64-linux-android armv7-linux-androideabi
```

## 3. Strategi Entry Point Khusus Petugas

Gunakan ulang komponen React web tanpa menduplikasi logika check-in:

1. Buat entry point Vite terpisah (mis. `staff.html` + `src/staff-main.tsx`) yang hanya memuat:
   - Konfigurasi alamat API server.
   - Login petugas (`/api/v1/auth/...`).
   - Pemilih acara yang ditugaskan.
   - Layar `CheckIn` (termasuk `OfflineCheckInPanel`, `CameraScanner`, dan fallback kode manual).
2. Muat pustaka `jsqr` dan kamera secara *lazy* hanya di layar scan agar ukuran bundle awal tetap kecil.
3. Arahkan `frontendDist` di `tauri.conf.json` ke hasil build Vite khusus petugas (mis. `dist-staff`).

## 4. Konfigurasi API, Jaringan Lokal & CORS

Aplikasi Android dapat terhubung ke server publik (HTTPS) maupun server lokal di jaringan Wi-Fi yang sama ketika akses internet masjid/lokasi terbatas.

### Pada server Eventin (`server/.env`)

- `AUTH_BASE_URL`: alamat server yang dapat dijangkau HP petugas.
- `CORS_ALLOWED_ORIGINS`: izinkan origin WebView Tauri Android:
  - Android WebView default Tauri 2: `http://tauri.localhost` dan `https://tauri.localhost` (serta `tauri://localhost` bila diperlukan).
- Untuk **server lokal tanpa internet**, gunakan TLS internal atau pastikan perangkat Android mengizinkan alamat lokal tersebut secara eksplisit hanya pada build pengujian/jaringan tepercaya. Jangan mematikan verifikasi HTTPS untuk build produksi publik.

### Catatan idempotensi & batas laju

- Setiap scan offline dibuat dengan `X-Idempotency-Key` berformat UUID v4 yang tetap sama saat dicoba ulang (*retry*).
- Server (`POST /api/v1/events/{id}/checkins`) tetap menjadi sumber kebenaran tunggal:
  - `201 Created` (`accepted`) → antrean berubah menjadi `synced`.
  - `409 Conflict` (`already_checked_in` atau `checked_out`) → antrean berubah menjadi `conflict` dan menampilkan keputusan server.
  - Gangguan jaringan/timeout → antrean tetap `pending` dan berhenti sementara agar urutan terjaga.
  - Penolakan permanen (4xx selain 409) → antrean menjadi `failed` agar petugas dapat meninjau atau mencoba ulang.
- Saat banyak HP petugas berbagi satu IP Wi-Fi lokal, perhatikan batas laju API pada server (lihat catatan di [arsitektur.md](arsitektur.md#transaksi-dan-permintaan-ulang)).

## 5. Izin Kamera & Fallback Android

- Tambahkan izin kamera di `AndroidManifest.xml` yang dihasilkan Tauri:

```xml
<uses-permission android:name="android.permission.CAMERA" />
```

- Uji skenario **izin kamera ditolak** oleh pengguna:
  - Tampilkan pesan yang jelas dengan tombol kembali ke input kode manual.
  - Pastikan pencarian nama/nomor HP dan pemindai barcode/QR USB-Bluetooth tetap berfungsi normal.
- Pertahankan penyimpanan antrean lokal (`localStorage`) ketika aplikasi ditutup paksa (*force-close*). Untuk volume scan offline yang sangat besar di masa depan, antarmuka `StorageLike` pada `offline-checkin-queue.ts` dapat diganti dengan adapter SQLite/plugin Tauri tanpa mengubah UI atau logika sinkronisasi.

## 6. Build APK Lewat GitHub Actions CI

Workflow [`android-apk.yml`](../.github/workflows/android-apk.yml) berjalan saat tag `v*` di-push atau dijalankan manual (**Actions → Android APK → Run workflow**). Langkahnya: pasang JDK 17, Android SDK/NDK, Rust (`aarch64-linux-android`, `armv7-linux-androideabi`), Node + pnpm, jalankan `pnpm build`, `pnpm tauri android init` bila `src-tauri/gen/android` belum ada (sekaligus menambahkan izin `CAMERA`), lalu build APK universal (arm64 + armv7). Unduh `.apk` dari bagian **Artifacts** pada run tersebut; checksum SHA-256 tercetak di log langkah *Checksum APK*.

- **Tanpa secret:** APK debug (`--debug`, ditandatangani kunci debug) untuk uji internal.
- **Dengan secret keystore:** APK rilis ditandatangani `apksigner`. Atur di **Settings → Secrets and variables → Actions** (jangan commit file `.jks`/`.keystore` atau kata sandinya):

| Secret | Isi |
| --- | --- |
| `ANDROID_KEYSTORE_BASE64` | Isi keystore rilis dalam base64 (`base64 -w0 release.jks`) |
| `ANDROID_KEYSTORE_PASSWORD` | Kata sandi keystore |
| `ANDROID_KEY_ALIAS` | Alias kunci di keystore |
| `ANDROID_KEY_PASSWORD` | Kata sandi kunci |

Build lokal tetap bisa dilakukan dari `web/` dengan toolchain pada bagian 2:

```sh
pnpm tauri android init
pnpm tauri android build --apk --target aarch64 --target armv7
```

## 7. Checklist Uji Perangkat Nyata & Metrik Rilis

Sebelum menandai [v0.7](fitur.md#v07) selesai, uji pada minimal dua HP Android (termasuk kelas bawah) dan catat metrik berikut:

| Skenario / Metrik | Yang diverifikasi |
| --- | --- |
| Ukuran APK rilis per ABI | Catat ukuran untuk `arm64-v8a` dan `armeabi-v7a` |
| Waktu buka kamera | Waktu dari mengetuk **Pindai QR** sampai preview siap |
| Kecepatan deteksi QR | Latensi pembacaan QR pada pencahayaan luar ruangan / HP kelas bawah |
| Izin kamera ditolak | Pesan jelas dan fallback kode manual tetap berjalan |
| Force-close saat offline | Scan yang sudah masuk antrean tetap ada setelah aplikasi dibuka ulang |
| Konflik dua perangkat offline | Pindai QR yang sama di dua HP offline lalu online-kan kembali; server mencatat satu kehadiran dan HP kedua menampilkan kartu konflik beserta waktu & gerbang server |
| Sinkronisasi ulang idempoten | Klik **Sinkronkan** atau ulang koneksi tidak menggandakan catatan di server |
