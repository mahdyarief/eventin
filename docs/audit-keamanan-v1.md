# Audit Keamanan v1.0 — Eventin

- **Tanggal:** 2026-12-27
- **Branch / Worktree:** `feat/v1.0-security-audit` (`/home/dy/tmp/eventin-wt-sec`)
- **Commit dasar:** `4188332` (`Merge pull request #6 from mahdyarief/feat/v0.8-islamic-events`)
- **Cakupan:** otorisasi per acara (`routes.go` & handlers), privasi data jamaah (PII/logging/export), keamanan QR & token tiket, pemulihan akun & tiket, pengelolaan rahasia, dan XSS/SQLi.

## Ringkasan Eksekutif

Secara umum, postur keamanan Eventin v1.0 sudah baik: seluruh rute pengelolaan `/:id/...` menerapkan `m.Authorization` dan pemeriksaan `h.managed(c, managerOnly)`, query database menggunakan placeholder berparameter, sanitasi HTML memakai allowlist tokenizer (`golang.org/x/net/html` di server dan `DOMParser` di klien), file unggahan dibatasi tipe/ukuran dengan nama UUID dan `X-Content-Type-Options: nosniff`, serta mayoritas endpoint PII memasang `Cache-Control: no-store`.

Ditemukan beberapa temuan risiko **Menengah** dan **Rendah** (tanpa temuan Kritis/Tinggi), ditambah dua temuan sampingan non-keamanan (bug fungsional `pathID`). Dua perbaikan backend kecil yang aman telah diterapkan langsung pada branch ini (`SEC-03` dan `SEC-05`).

| ID | Severity | Kategori | Status | Ringkasan |
|---|---|---|---|---|
| SEC-01 | Menengah | QR & Token Tiket | **Diperbaiki** | Token & kode tiket plaintext disimpan di tabel `tickets` |
| SEC-02 | Menengah | Privasi / Token | **Diperbaiki** | `email_jobs.payload` menyimpan token QR & tautan pemulihan dalam bentuk plaintext setelah terkirim (tuntas dibersihkan termasuk `ticket_codes` di PR #14) |
| SEC-03 | Rendah | Otorisasi | **Diperbaiki** | `POST /api/v1/email-template/preview` tidak memasang middleware `m.SuperUser` |
| SEC-04 | Rendah | XSS (Defense-in-Depth) | **Diperbaiki** | `RichTextEditor.tsx` menulis `value` langsung ke `el.innerHTML` tanpa `sanitizeRichHtml` |
| SEC-05 | Rendah | Privasi / Caching | **Diperbaiki** | `GET /api/v1/email-jobs` dan `GET /api/v1/events/:id/email-jobs` belum memasang `Cache-Control: no-store` |
| SEC-06 | Rendah | Pemulihan Tiket / Rate Limit | **Diperbaiki** | Endpoint `POST /api/v1/events/:slug/ticket-requests` hanya dilindungi batas API umum (120 req/mnt/IP) |
| SEC-07 | Info | Privasi / Caching | **Diperbaiki** | Beberapa endpoint daftar internal (`staff`, `volunteers`, `waitlist`) belum memasang `Cache-Control: no-store` |
| SEC-08 | Info | Pengelolaan Rahasia / Operasional | **Diperbaiki** | `email-jobs` memakai `uuid.Nil` pada `eventID` untuk email pemulihan tiket & email generik |
| BUG-01 | Info (Non-Keamanan) | Fungsional | **Diperbaiki** | `pathID(c, "registrationId")` dan `pathID(c, "certificateId")` selalu membaca parameter `:id` (selesai di PR #8) |

---

## Detail Temuan

### SEC-01 — Token & Kode Tiket Plaintext di Tabel `tickets`
- **Severity:** Menengah
- **Status:** **Diperbaiki** pada branch `feat/sec01-ticket-encryption`
- **Bukti:**
  - `server/internal/repositories/ticket.go:87,167` (beserta `family_registration.go`, `attendee.go`, `approval.go`, `waitlist.go`, `attendee_import.go`)
  - `server/internal/repositories/ticket_export.go:41,79,112,160,191`
- **Dampak:** Jika isi database bocor (backup dump atau akses baca SQL), seluruh token QR dan kode masuk aktif dapat diekstrak secara langsung sehingga perlindungan `token_hash`/`code_hash` menjadi tidak efektif.
- **Perbaikan:** Menambahkan paket `server/internal/lib/ticketcrypto` dengan enkripsi *at rest* AES-256-GCM berprefix versi `enc:v1:...` (nonce acak 12 byte per nilai). Kunci diambil dari `TICKET_ENCRYPTION_KEY` (hex 64 karakter, base64 32 byte, atau passphrase) dan bila tidak diisi diturunkan melalui HKDF-SHA256 dari `AUTH_SECRET` / `APP_SECRET`. Seluruh penulisan `token` dan `code` ke tabel `tickets` kini dienkripsi, sementara pembacaan ekspor PDF/QR ZIP/badge mendekripsi nilai berprefix `enc:v1:` dan tetap kompatibel mundur membaca nilai plaintext lama. Dilengkapi unit test roundtrip, kompatibilitas mundur, penolakan tamper/kunci salah, dan resolusi kunci env.

### SEC-02 — `email_jobs.payload` Menyimpan Token & Tautan Pemulihan Plaintext
- **Severity:** Menengah
- **Status:** **Diperbaiki** pada branch `feat/hardening-security-fixes` (PR #8) dan disempurnakan di **PR #14** (`d966e3b` / `b196cc8`)
- **Bukti:**
  - `server/internal/handlers/ticket_email.go:132,143` (URL tiket & `TicketAttachmentSpec.Token` disimpan dalam JSON payload)
  - `server/internal/handlers/ticket_email.go:205-213` (tautan pemulihan tiket disimpan di `Text`/`HTML` payload)
  - `server/internal/repositories/email_job.go:100-110` (`MarkSent` tidak membersihkan `payload`)
  - Catatan positif: `models.EmailJob.Payload` memiliki tag `json:"-"` (`server/internal/models/email.go:55`), sehingga payload **tidak** bocor lewat respons API.
- **Dampak:** Backup database atau akses baca langsung ke tabel `email_jobs` mengungkap tautan tiket aktif dan token pemulihan yang pernah dikirim.
- **Perbaikan:** Pada PR #8, `EmailJobRepository.MarkSent` mulai membersihkan `text`, `html`, dan `attachments` pada `email_jobs.payload` saat status berubah menjadi `sent`. Pada PR #14 (`b196cc8`), pembersihan disempurnakan sehingga `ticket_codes` juga ikut dihapus (`scrubbed`) dan tidak lagi tersimpan setelah email terkirim. Helper `emailqueue.ScrubSentPayload` dilengkapi unit test.

### SEC-03 — `POST /api/v1/email-template/preview` Tanpa `m.SuperUser`
- **Severity:** Rendah
- **Status:** **Diperbaiki** pada branch ini
- **Bukti:**
  - `server/cmd/api/routes.go:64-66` — `GET /email-template` dan `PUT /email-template` menggunakan `m.Authorization, m.SuperUser`, sedangkan `POST /email-template/preview` hanya menggunakan `m.Authorization`.
- **Dampak:** Pengguna terautentikasi biasa (jamaah) dapat memanggil endpoint preview template email admin. Data yang dikembalikan hanya memakai contoh statis dan informasi penyelenggara publik, sehingga dampaknya rendah, namun tidak konsisten dengan kebijakan RBAC.
- **Perbaikan:** Menambahkan middleware `m.SuperUser` pada `v1.Post("/email-template/preview", m.Authorization, m.SuperUser, h.EmailTemplate.Preview)`.

### SEC-04 — `RichTextEditor` Menulis `innerHTML` Tanpa Sanitasi Klien
- **Severity:** Rendah (Defense-in-Depth)
- **Status:** **Diperbaiki** pada branch `feat/hardening-security-fixes`
- **Bukti:**
  - `web/src/components/events/admin/RichTextEditor.tsx:39-40` (`el.innerHTML = value`)
- **Dampak:** Jika deskripsi acara yang diterima dari API atau draft lokal mengandung HTML berbahaya (mis. dari data lama atau perubahan langsung di DB), markup tersebut dapat dirender langsung di browser admin. Server sudah melakukan sanitasi allowlist dan halaman publik (`EventDescription.tsx`) juga menggunakan `sanitizeRichHtml`.
- **Perbaikan:** Mengimpor `sanitizeRichHtml` dari `@/lib/safe-html` dan mengubah penulisan menjadi `el.innerHTML = sanitizeRichHtml(value)`.

### SEC-05 — Endpoint Daftar Antrean Email Tanpa `Cache-Control: no-store`
- **Severity:** Rendah
- **Status:** **Diperbaiki** pada branch ini
- **Bukti:**
  - `server/internal/handlers/email_job.go:129-138` (`List`) dan `server/internal/handlers/email_job.go:203-216` (`ListEmailJobs`). Endpoint `History` (`line 176`) sudah memasang header tersebut.
- **Dampak:** Daftar antrean email berisi alamat email penerima (PII jamaah); tanpa `no-store`, respons berisiko tersimpan di cache browser atau proxy.
- **Perbaikan:** Menambahkan `c.Set("Cache-Control", "no-store")` pada `List` dan `ListEmailJobs`.

### SEC-06 — Rate Limit Khusus Pemulihan Tiket
- **Severity:** Rendah
- **Status:** **Diperbaiki** pada branch `feat/hardening-security-fixes`
- **Bukti:**
  - `server/cmd/api/routes.go:153` (`events.Post("/:slug/ticket-requests", h.Event.RequestRecovery)`) sebelumnya berada di grup `v1` dengan batas `apiRateLimit = 120` req/mnt/IP (`routes.go:17,45`).
  - Catatan positif: query `RequestRecovery` (`server/internal/repositories/ticket.go:103-116`) sudah menerapkan cooldown 1 menit per tiket dan respons API selalu `202 Accepted` (anti-enumerasi).
- **Perbaikan:** Menambahkan middleware `middlewares.TicketRecoveryRateLimit(exemptLoopback, exemptIPs)` dengan batas 5 req/mnt per kombinasi IP+slug pada `POST /api/v1/events/:slug/ticket-requests`, beserta unit test.

### SEC-07 — Header `Cache-Control: no-store` pada Endpoint Daftar Internal Lainnya
- **Severity:** Info
- **Status:** **Diperbaiki** pada branch `feat/hardening-security-fixes`
- **Bukti:** Endpoint `ListStaff`, `ListVolunteers`, `ListVolunteerShifts`, dan `ListWaitlist` belum menetapkan `Cache-Control: no-store`.
- **Perbaikan:** Menambahkan `c.Set("Cache-Control", "no-store")` pada `ListStaff`, `ListVolunteers`, `ListVolunteerShifts`, dan `ListWaitlist`.

### SEC-08 — `event_id` Kosong (`uuid.Nil`) pada Email Pemulihan & Generik
- **Severity:** Info
- **Status:** **Diperbaiki** (untuk email pemulihan tiket) pada branch `feat/hardening-security-fixes`
- **Bukti:** `server/internal/handlers/ticket_email.go:210,222` sebelumnya meneruskan `uuid.Nil` ke `enqueueEmailJob`.
- **Perbaikan:** `EventRepository.RequestRecovery` kini mengembalikan `r.event_id` lewat `RETURNING r.event_id`, dan `EventHandler.sendRecovery` meneruskan `eventID` tersebut ke `enqueueEmailJob`. Email generik (`deliver`) tetap memakai `uuid.Nil` karena tidak terikat satu acara.

### BUG-01 — Ketidaksesuaian Nama Parameter pada `pathID(...)` (Temuan Sampingan)
- **Severity:** Info (Non-Keamanan — fail-closed ke 404)
- **Status:** **Diperbaiki** pada **PR #8** (`30296c1` / `5cde4d8`)
- **Bukti:**
  - `server/internal/handlers/common.go:17-23` sebelumnya selalu memanggil `lib.ContextParamUUID(c, "id")`.
  - `server/internal/handlers/ticket_pdf.go:93` (`DownloadAttendeeTicketPDF`) dan `line 180` (`DownloadAttendeeBadgePDF`) memanggil `pathID(c, "registrationId")` padahal rute menggunakan `:registrationId`.
  - `server/internal/handlers/series.go:213` (`DownloadCertificatePDF`) memanggil `pathID(c, "certificateId")` padahal rute menggunakan `:certificateId`.
- **Perbaikan:** `pathID` diperbaiki agar membaca nama parameter yang diberikan (`registrationId`, `certificateId`, dan sebagainya) beserta unit test di `server/internal/handlers/ticket_pdf_test.go`.

---

## Ringkasan Kontrol yang Sudah Baik

1. **Otorisasi per acara:** Semua rute `events/:id/...` di `routes.go` memakai `m.Authorization` dan memanggil `h.managed(c, true/false)` di handler. `AttendeeDirectory`, `AttendeeHistory`, dan `EmailJob.History` melakukan scoping sesuai peran `manager`/`super_user`.
2. **Keamanan QR & token:** Token menggunakan 32 byte acak dari `crypto/rand` (256-bit entropi), kode manual 12 karakter base32 (~60-bit), hash disimpan dengan SHA-256, pemulihan tiket memiliki masa berlaku 30 menit, cooldown 1 menit, dan bersifat sekali pakai di dalam transaksi (`FOR UPDATE`).
3. **Pemulihan akun (Authula):** `PasswordResetExpiresIn: 1h`, `RequireEmailVerification: true`, `AutoSignIn: false`, hook `refuseUnverified` mengembalikan `ErrInvalidCredentials` (anti-enumerasi), `AfterChangePassword` mencabut seluruh sesi aktif pengguna, cookie `HttpOnly` + `SameSite=Lax` + `Secure` di luar development, CSRF dicegah oleh middleware `CrossOrigin`, dan `authRateLimit = 30` req/mnt/IP.
4. **Pengelolaan rahasia:** Tidak ada file `.env` atau kredensial privat ter-commit di git; `validateFlag` menolak `APP_SECRET < 32` karakter, menolak `DEBUG=true` di production, dan menolak override `DATABASE_URL`/`SECRET` bawaan Authula.
5. **XSS & SQLi:** Sanitasi HTML berbasis allowlist pada server (`sanitize/html.go`, `emailtpl/emailtpl.go`) dan klien (`safe-html.ts`); ekspor CSV/XLSX memitigasi formula injection (`safeSpreadsheetCell` + `inlineStr`); seluruh query SQL menggunakan placeholder berparameter; tidak ada logging PII di `app.Logger` maupun `BaseRepository` (hanya teks SQL tanpa argumen saat debug).
6. **File unggahan:** Banner dan materi PDF divalidasi tipe/signature dan batas ukuran (3 MiB), disimpan dengan nama UUID ter-validasi regex, serta disajikan dengan `X-Content-Type-Options: nosniff`.

## Batas Verifikasi

- Audit dilakukan secara statis pada kode sumber di `/home/dy/tmp/eventin-wt-sec`; tidak dilakukan pengujian penetrasi dinamis (*runtime pentest*) terhadap instance live maupun audit internal penuh terhadap dependensi pihak ketiga `github.com/Authula/authula` (termasuk perilaku internal rute `POST /email-password/change-password`).
- Rate limiter dan cache idempotency berjalan *in-memory* (sesuai catatan di kode) sehingga perlu penyimpanan bersama jika di-scale lebih dari 1 replika.
