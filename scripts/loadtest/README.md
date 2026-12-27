# Uji Beban Ringan Eventin

Skrip di folder ini ([loadtest.mjs](loadtest.mjs)) memakai Node.js bawaan (`>= 22`) tanpa dependensi tambahan untuk memverifikasi tiga skenario utama v1.0 dari [docs/fitur.md](../../docs/fitur.md#v10):

1. **Registrasi serentak (`register`)** — banyak permintaan paralel ke `POST /api/v1/events/:slug/registrations`.
2. **Perebutan kuota terakhir (`last-quota`)** — semua worker menembak acara berkuota `1` secara bersamaan. Server harus menerbitkan tepat **satu** tiket (`201`).
3. **Scan serentak (`scan`)** — banyak petugas memindai tiket yang sama ke `POST /api/v1/events/:id/checkins` dengan `X-Idempotency-Key` berbeda. Server harus menerima tepat **satu** check-in (`201`) dan menolak sisanya (`409 already_checked_in`).

## Prasyarat lingkungan

- Server API Eventin berjalan di lingkungan lokal/staging terisolasi (bukan produksi).
- Data contoh telah dimuat dari [seed-demo.sql](../seed-demo.sql).
- Perhatikan batas laju default di `server/cmd/api/routes.go`: `apiRateLimit = 120` permintaan/menit per IP. Untuk pengujian lokal tanpa terkena `429`, jalankan server dengan `APP_ENV=development` atau masukkan IP penguji ke `RATE_LIMIT_EXEMPT_IPS`.

## Menjalankan skenario

### 1. Validasi opsi (tanpa mengirim trafik)

```sh
node scripts/loadtest/loadtest.mjs --dry-run --scenario all
```

### 2. Registrasi serentak

Untuk acara yang mengaktifkan kuota area ikhwan/akhwat (`enable_area_quota: true`), gunakan flag `--area ikhwan`, `--area akhwat`, atau `--area both` (bergantian). Jika `--area` tidak diisi, skrip mendeteksi otomatis konfigurasi area acara dari `GET /api/v1/events/:slug` (dan memakai fallback `ikhwan` untuk `kajian-demo-keluarga` bila deteksi gagal). Anda juga dapat menyetel variabel lingkungan `EVENTIN_AREA`.

```sh
node scripts/loadtest/loadtest.mjs \
  --scenario register \
  --base-url http://localhost:8080 \
  --slug kajian-demo-keluarga \
  --area both \
  --requests 40 \
  --concurrency 10
```

### 3. Perebutan kuota terakhir

Pastikan acara `uji-beban-kuota-terakhir` masih memiliki sisa kuota `1`.

```sh
node scripts/loadtest/loadtest.mjs \
  --scenario last-quota \
  --base-url http://localhost:8080 \
  --last-quota-slug uji-beban-kuota-terakhir \
  --concurrency 10
```

Kriteria lulus: `statuses["201"] === 1` dan tidak ada status `5xx`.

### 4. Scan serentak

Gunakan cookie sesi petugas/pengelola yang ditugaskan pada acara terkait, serta token atau kode tiket yang belum pernah di-check-in.

```sh
node scripts/loadtest/loadtest.mjs \
  --scenario scan \
  --base-url http://localhost:8080 \
  --event-id 01960000-0000-7000-8000-000000000301 \
  --cookie "authula.session_token=..." \
  --code DEMOCODE0001 \
  --concurrency 10
```

Kriteria lulus: `statuses["201"] === 1` dan `statuses["409"] === concurrency - 1`.

## Format keluaran dan pelaporan hasil

Skrip mencetak ringkasan JSON ke `stdout` berisi jumlah permintaan, durasi total (`totalMs`), distribusi status HTTP (`statuses`), latensi `p50Ms`/`p95Ms`/`maxMs`, serta status `assertion` untuk skenario `last-quota` dan `scan`. Catat spesifikasi mesin (CPU/RAM), versi PostgreSQL/Go, dan hasil JSON tersebut pada catatan rilis saat uji beban penuh dijalankan.
