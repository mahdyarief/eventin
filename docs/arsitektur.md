# Rancangan teknis Eventin 0.1

Dokumen ini merangkum desain [rilis web](fitur.md). Endpoint yang sudah tersedia tercantum di [README](../README.md#api-contract).

## Batas aplikasi

Pertahankan satu API Go dan satu PostgreSQL untuk semua pintu. React melayani halaman publik serta panel petugas. Gunakan struktur [server](../server/README.md) untuk handler, DTO, repository dan migrasi berpasangan. Pisahkan halaman publik dari rute yang membutuhkan sesi Authula. Seorang pengguna dapat mengelola acara A dan hanya memindai acara B.

| Data | Aturan |
| --- | --- |
| events | Slug unik, waktu tersimpan sebagai timestamptz, zona waktu IANA untuk tampilan, kapasitas positif. Pisahkan status publikasi dari waktu buka dan tutup registrasi. |
| event_staff | Pasangan event_id dan user_id unik. Pengelola dapat mengatur acara dan ekspor. Petugas hanya dapat memvalidasi tiket dan melihat hasil untuk acara yang ditugaskan. |
| registrations | Simpan nama, email yang dinormalisasi dan nomor opsional. Terapkan keunikan email per acara untuk rilis pertama. |
| tickets | Satu tiket per registrasi. Simpan hash token QR acak berentropi tinggi, hash kode manual dan waktu pencabutan. Hindari identitas jamaah di QR dan log. |
| checkins | Satu baris per ticket_id dengan batas unik, waktu server, identitas petugas dan gerbang. Jika dukungan sesi ditambahkan, ubah keunikan menjadi pasangan tiket dan sesi. |

## Kontrak API

Semua path memakai awalan `/api/v1`. Gunakan format respons bawaan Govi dan kode hasil yang stabil agar web dan APK bisa memakai terjemahan yang sama.

| Metode dan path | Akses | Hasil |
| --- | --- | --- |
| GET /events/{slug} | Publik | Detail acara terbit dan status pendaftaran |
| POST /events/{slug}/registrations | Publik | 201 beserta tiket untuk pendaftaran baru, 409 jika penuh atau ditutup. Untuk email terdaftar, arahkan ke pemulihan melalui email tanpa membuka tiket lama. |
| POST /events/{slug}/ticket-requests | Publik | 202 dengan pesan yang sama untuk setiap alamat valid. Tautan sekali pakai memerlukan konfirmasi pemilik sebelum rotasi token. |
| POST /events/{slug}/ticket-replacements | Pemilik tautan | Konfirmasi token sekali pakai, ganti kode dan QR, terbitkan tiket baru |
| POST /events/{slug}/ticket-preview | Pemilik tiket | Render QR untuk token yang cocok dengan acara |
| POST /events | Super user | Buat draf atau terbitkan acara |
| PATCH /events/{id} | Pengelola | Perbarui jadwal, terbitkan acara atau tutup registrasi |
| PUT /events/{id}/staff | Pengelola acara | Tetapkan peran berdasarkan email akun |
| POST /events/{id}/checkins | Petugas acara | 201 accepted, 409 already_checked_in dengan waktu pertama, 403 jika petugas tidak ditugaskan. Tolak tiket salah acara atau dicabut. |
| GET /events/{id}/summary | Panitia acara | Jumlah tiket aktif dan kehadiran beserta waktu pembaruan |
| GET /events/{id}/attendees.csv | Pengelola acara | Ekspor data minimum, lindungi sel dari interpretasi formula spreadsheet |

## Transaksi dan permintaan ulang

1. **Registrasi.** Kunci baris acara dengan `SELECT ... FOR UPDATE` dalam transaksi. Periksa status, waktu, duplikasi, dan jumlah tempat terpakai. Buat pendaftaran dan tiket dalam transaksi yang sama. Terapkan urutan penguncian yang sama saat mengubah kuota. Kirim email setelah commit. Gangguan email tetap memungkinkan jamaah menyimpan QR dari layar.
2. **Check-in.** Verifikasi penugasan petugas dan kunci tiket yang cocok dengan acara serta token. Validasi status tiket dan acara. Gunakan `INSERT INTO checkins (...) VALUES (...) ON CONFLICT (ticket_id) DO NOTHING RETURNING checked_at`. Jika hasil kosong, baca waktu pertama. Tampilkan gangguan server tersendiri agar petugas bisa mencoba lagi.
3. **Koneksi putus.** Simpan ID permintaan, sidik isi permintaan dan hasil check-in per acara dan petugas dalam transaksi yang sama. Ulangi dengan ID yang sama saat respons hilang. Scan baru dari perangkat lain harus tetap terdeteksi sebagai duplikat. [Cache idempotensi](../server/internal/middlewares/idempotency.go) hanya berlaku dalam satu proses.
4. **Jaringan bersama.** [Grup API](../server/cmd/api/routes.go) memiliki batas 120 permintaan per IP per menit. Rancang grup check-in dengan batas per petugas dan acara setelah autentikasi. Pastikan batas grup induk tidak memblokir semua HP pada Wi-Fi yang sama.

## Pengujian

Gunakan data sintetis dan PostgreSQL 18 terpisah. Angka berikut adalah skenario uji awal, bukan kapasitas terukur.

| Skenario | Hasil yang diharapkan |
| --- | --- |
| 50 email berbeda berebut tempat terakhir | Satu registrasi dan satu tiket baru. Kuota tetap terpenuhi. |
| Dua HP memindai QR yang sama serentak lewat dua proses API | Satu hasil diterima, satu duplikat, satu baris kehadiran. |
| Respons hilang sesudah commit lalu proses API dimulai ulang | ID permintaan yang sama mengembalikan hasil semula. |
| Petugas acara A mengirim token acara B | Akses ditolak tanpa membuka data peserta B. |
| Kamera gagal, email tertunda atau tiket diganti | Kode manual tetap berfungsi untuk tiket aktif. Kode dan QR lama ditolak setelah penggantian. |
| 10 HP mengirim 20 scan masing-masing dalam semenit lewat satu IP | Catat hasil 429, latensi p95, waktu tunggu koneksi database dan kesesuaian rekap dengan jumlah tiket unik. |

## Web dan Android

Pisahkan pembaca kamera dari komponen hasil scan. Gunakan kamera browser melalui HTTPS dan input manual sebagai cadangan. Pada rilis Android, buat entry point Vite khusus petugas dengan Tauri 2, gunakan konfigurasi alamat API HTTPS dan uji login, penyegaran sesi serta izin kamera pada perangkat nyata. Muat pustaka pemindai hanya di halaman scan. Bandingkan ukuran APK per ABI pada build rilis. Saat offline, tampilkan status tertunda sampai server memberi keputusan.

## Storefront, Kunci API, dan Server MCP

Fitur kustomisasi tampilan publik dan integrasi agent AI berjalan di atas REST API dan PostgreSQL yang sama (migrasi `000038_api_key_principal` dan `000039_storefront`). Panduan pemakaian untuk operator tersedia di [Panduan Agent AI & MCP](agent-mcp.md).

| Komponen | Lokasi & tanggung jawab |
| --- | --- |
| Paket storefront | `server/internal/lib/storefront` — validasi skema JSON versi 1 (maks 16 KB), aturan OKLCH & kontras WCAG dari `tokens.json`, generator CSS `.light-scope`, ekspor/impor `eventin.storefront`, dan penandatangan token pratinjau HMAC-SHA256. |
| Konstanta kode galat | `server/internal/lib/storefront/errors.go` — satu sumber utama konstanta kode galat `Issue.Code` (`contrast`, `not_pastel`, `unknown_field`, `invalid_hex`, `too_long`, `not_solid`, `surface_too_dark`, `unsupported_schema_version`, `invalid_type`, `invalid_text`, `invalid_json`, `duplicate_key`, `trailing_data`, `unsupported_format`). |
| Penyimpanan revisi | Tabel `storefront_revisions` (append-only, mencatat `created_by` dan `api_key_id`) dan baris tunggal `storefront_state` yang dikunci `FOR UPDATE` pada setiap mutasi. Setiap perubahan masuk `access_audit_logs` dalam transaksi yang sama. |
| Render server-side | `server/internal/web` menyuntikkan `<title>`, meta Open Graph, dan `<style>html .light-scope{...}</style>` ke HTML awal agar tidak terjadi kedip warna hijau. |
| Logo dan ikon situs | `server/internal/lib/siteimage` mendekode unggahan (PNG dan JPG saja) satu per satu, setelah membatasi dimensi dan jumlah pemindaian JPG, lalu membuat ikon persegi 192 dan 512 piksel dengan pustaka standar. Berkas disimpan di `UPLOAD_DIR/site` dengan nama UUID buatan server; nama berkasnya ada di `organizer.logo_file` dan `organizer.icon_file` (migrasi `000040_organizer_images`). `server/internal/web/brand.go` menulis tag ikon dan `/site.webmanifest` hanya bila ada gambar, sehingga HTML instalasi tanpa logo tidak berubah. |
| Gambar beranda | Jalur unggah yang sama (`siteimage.ProcessPhoto`) mengode ulang foto menjadi JPG maksimal 1600 piksel sesuai orientasi EXIF, sehingga metadatanya hilang. `organizer.hero_file` dan `organizer.hero_hidden` (migrasi `000041_organizer_hero`) menentukan gambar atau tanpa gambar. `server/internal/web/share_image.go` memilih gambar tautan, dan tag `site-hero` mencegah ilustrasi bawaan tampil sekejap. |
| Merek di email | `handlers.EmailBranding` mengubah identitas situs menjadi data merek, dan `server/internal/lib/emailtpl/brand.go` menulis kepala dan kaki semua email. `server/internal/lib/authmail` menggantikan plugin email Authula: teks akun berbahasa Indonesia dipasang lewat variabel `AUTHULA_TEMPLATE_*` (nilai dari operator didahulukan), lalu dibungkus tata letak yang sama. Identitas dibaca pada setiap email. Logo memakai `/api/v1/media/site/logo`, karena URL unggahan hilang saat logo diganti. |
| Autentikasi kunci API | `server/internal/middlewares/api_key.go` — hak efektif kunci = **irisan scope kunci dengan izin pembuatnya saat ini** (`IsSuperuser` selalu `false`; `settings.manage` tidak pernah masuk `permission.KeyScopes`). |
| Tulis acara dengan kunci API | `POST` dan `PATCH /api/v1/events`, serta rute `banner`, menerima kunci dengan `events.edit`. `handlers/event_key_write.go` menurunkan batas kunci menjadi `repositories.EventWrite`, yang diperiksa pada baris acara terkunci dan dicatat ke log audit dalam transaksi yang sama. `events.edit_published` (migrasi `000042_events_edit_published`) hanya membatasi kunci; sesi panel tidak memakainya. |
| Server MCP | `server/cmd/api/mcp_routes.go` & `server/internal/mcpserver` — endpoint `/mcp` (Streamable HTTP, khusus `X-API-Key`, menolak sesi/cookie dan batch JSON-RPC array). Memanggil REST internal melalui `FiberCaller` sehingga validasi, otorisasi, dan error envelope tetap satu pintu. |

### Keputusan desain dan keterbatasan yang diketahui

- **Tautan pratinjau:** berlaku selama **30 menit** (`PreviewTokenTTL`) sampai habis waktunya dan **tidak bisa dicabut lebih awal**. Pratinjau revisi riwayat (`history`) diperbolehkan. Endpoint publik `POST /api/v1/storefront/preview` hanya membuka `revision`, `state`, `css`, dan `seo` (tanpa catatan, aktor, maupun ID internal).
- **Pembatasan akun khusus storefront:** pengguna yang hanya memiliki izin `storefront.edit` dan/atau `storefront.publish` (tanpa `can_manage` maupun `settings.manage`) diarahkan dan dibatasi hanya dapat membuka `/settings` bagian tampilan. **Riwayat tampilan** membutuhkan `storefront.edit`, dan tombol pemulihannya juga membutuhkan `storefront.publish`. Akun yang hanya punya `storefront.publish` melihat pemberitahuan bahwa `storefront.edit` belum dimiliki.
- **Jangkauan kunci acara:** `Access.ReachesAllEvents` menyimpan jangkauan pembuat kunci, sehingga kunci `events.edit` tanpa `events.view` tetap menjangkau acara yang dijangkau pembuatnya. `events.edit` pada kunci juga membawa `events.create` selama pembuatnya memilikinya.
- **Versi acara:** tabel `events` tidak punya kolom versi, jadi `version` memakai `xmin` PostgreSQL, yang berganti pada setiap penulisan baris. Nilainya juga berganti setelah pemulihan cadangan; akibatnya hanya satu jawaban 409. Kunci selalu terikat pada versi yang dibaca permintaannya, dan `expected_version` memperluasnya ke pembacaan sebelumnya. Panel belum mengirim versi, sehingga penyimpanan dari dua tab panel masih dapat saling menimpa.
- **Poster lewat kunci API:** `siteimage.CheckPoster` membaca ukuran dan struktur berkas tanpa mengalokasikan piksel. Unggahan panel tetap memakai pemeriksaan lama.
- **Penerusan `Retry-After`:** `FiberCaller.CallWithRetryAfter` meneruskan header HTTP `Retry-After` ke formatter galat MCP agar respons 429 pada tool Tahap 1 melaporkan jumlah detik tunggu.
- **Pemisahan hak terbit dan ubah:** kunci yang hanya punya `storefront.publish` dapat menerbitkan dan memulihkan tampilan, tetapi ditolak 403 saat membaca atau mengubah draf. Nilai `previous_revision` berasal dari transaksi penerbitan, sehingga `publish_storefront` tidak perlu membaca konfigurasi lebih dulu.
- **Token pratinjau di browser:** waktu kedaluwarsa di dalam token hanya dipakai tab untuk membuang token dari `sessionStorage` dan melepas tema pratinjau. Keabsahan token tetap ditentukan server. Judul SEO pratinjau hanya diterapkan di `/`; halaman lain memakai judulnya sendiri.
- **Teks yang tidak dapat disimpan:** teks dengan byte NUL dijawab 422 bila ditangkap validasi konfigurasi storefront, atau 400 bila ditolak `PUT /api/v1/organizer` atau baru ditolak PostgreSQL (SQLSTATE `22021` dan `22P05`, dipetakan di `apperr.From`).
- **Keterbatasan pembatas laju:** seluruh pembatas laju (`RateLimit`, `ScanRateLimit`, `APIKeyRateLimit`, dsb.) disimpan **di memori, per replika**, sehingga setiap replika memiliki kuota sendiri bila dijalankan lebih dari satu instance.
- **Halaman login:** bila tema storefront tayang, `/admin` dan `/sign-in` masuk `.light-scope` sehingga selalu terang dan tanpa pemilih tema, karena kontras tema hanya divalidasi di permukaan terang. Tanpa tema, keduanya mengikuti mode terang atau gelap aplikasi.
