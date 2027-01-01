# Review desain Eventin dengan Impeccable

Tanggal 1 Januari 2027, commit dasar `0dd87c0`. *Ditinjau dalam satu alur, bukan dua peninjau terpisah, karena tugas ini tidak boleh memakai agen pembantu.*

## Ringkasan

**DESIGN.md belum pernah ada di repo ini.** Karena itu tidak ada isi lama yang bisa dinilai. Saya menyusun [DESIGN.md](../DESIGN.md) dari token, komponen, dan tampilan nyata, lalu menilai implementasi `web/` terhadap kriteria Impeccable.

- **Audit teknis: 11 dari 20, Acceptable.** Aplikasi berfungsi, tetapi perlu perbaikan berarti.
- **Critique UX: 28 dari 40.** Angkanya masuk pita Good, tetapi Impeccable membatasi predikat menjadi Acceptable selama ada temuan penting.
- **Temuan: 0 kritis, 7 penting, 18 minor.**
- Beranda publik sudah mempunyai identitas yang jelas. Masalah terbesar adalah halaman publik lain dan panel admin yang melewati token sehingga warnanya terpecah.

## Skor Impeccable

### Audit

| Area | Skor | Alasan utama |
| --- | --- | --- |
| Aksesibilitas | 2/4 | Label dan ring fokus umumnya ada. Kontras gagal di beberapa komponen bersama dan bahasa dokumen salah. |
| Performa | 3/4 | Rute dipecah otomatis. Font dimuat lewat `@import` jarak jauh. Dinilai dari kode, belum diukur. |
| Tema | 2/4 | Token lengkap untuk tiga cakupan, tetapi ada 314 hex mentah dan 261 utilitas palet. |
| Responsif | 2/4 | Tidak ada gulir horizontal halaman di 390px. Kontrol lapangan kecil dan kepala `SectionCard` terpotong. |
| Integritas implementasi | 2/4 | Komponen bersama ada, tetapi tabel, isian, warna status, dan pola memuat punya banyak versi. |
| **Total** | **11/20** | **Acceptable** |

### Verdict per area

| Area | Verdict | Catatan |
| --- | --- | --- |
| Tipografi | Cukup | Satu keluarga huruf dan skala yang wajar. Ada ukuran 10–11px dan teks legal terlalu lebar. |
| Warna dan kontras | Perlu perbaikan | Tiga hijau untuk fungsi yang sama dan beberapa pasangan warna inti gagal ambang. |
| Spasi dan layout | Cukup | Lebar dan irama halaman admin konsisten. Banyak kartu di dalam kartu. |
| Komponen dan state | Perlu perbaikan | Primitif bagus, tetapi sering dilewati. |
| Motion | Cukup | Gerak hemat. Belum ada penanganan `prefers-reduced-motion`. |
| Aksesibilitas | Perlu perbaikan | Lihat temuan P1 sampai P4 dan P6. |
| Teks UI | Cukup | Bahasa Indonesia jelas dan sapaan `Anda` konsisten, tetapi komponen bersama masih berbahasa Inggris. |
| Responsif | Perlu perbaikan | Terutama layar check-in di ponsel. |

### Critique heuristik

| Aspek | Skor | Yang menaikkan skor |
| --- | --- | --- |
| Status sistem terlihat | 3 | Skeleton yang seragam |
| Sesuai bahasa pengguna | 3 | Hapus sisa bahasa Inggris |
| Mudah dibatalkan | 3 | Ganti dialog bawaan browser |
| Konsisten | 2 | Satu hijau, satu pola tabel, satu pola isian |
| Mencegah kesalahan | 3 | Validasi kontras warna tema |
| Mudah dikenali | 3 | Kolom aksi dan tab yang terpotong |
| Cepat untuk pengguna rutin | 3 | Pertahankan aksi massal dan pemindai USB |
| Tanpa elemen berlebih | 3 | Kurangi kartu bertumpuk dan metrik ganda |
| Pulih dari galat | 3 | Terjemahkan halaman galat |
| Bantuan | 2 | Bantuan kontekstual di formulir panjang |

## Temuan kritis

Tidak ada. Tidak ditemukan masalah yang selalu menghalangi alur utama.

## Temuan penting

**P1. Teks tombol hapus sulit dibaca di tema gelap.** Putih di atas merah terang hanya 2,77:1. Tema gelap adalah bawaan admin, dan tombol ini mengonfirmasi tindakan berisiko.
Bukti: `web/src/styles.css:85-86`, `web/src/components/ui/button.tsx:16-17`, `web/src/components/block/common/simple-alert-dialog.tsx:50`, `web/src/lib/providers/themes.tsx:13`.
Perbaikan: gunakan `--destructive-foreground` gelap di `.dark` (`oklch(0.205 0 0)` menghasilkan 6,19:1) dan hapus `text-white` di dialog.

**P2. Badge status check-in hampir tidak terbaca.** Teks putih di atas hijau dan kuning hanya 2,22:1 dan 1,91:1. Petugas membaca badge ini di riwayat scan dan hasil pencarian.
Bukti: `web/src/components/ui/badge.tsx:28-32`, dipakai tanpa `appearance="light"` di `ScanLogsPanel.tsx:201`, `CheckInAuditPanel.tsx:107`, `CheckInSearch.tsx:109`. Varian `destructive` `light` di tema gelap juga hanya 3,39:1.
Perbaikan: definisikan token status lalu pakai tampilan `light` untuk semua status.

**P3. Teks sekunder dipudarkan sampai di bawah ambang.** Label grup sidebar 2,64:1; tanggal Hijriah dan placeholder 3,23:1.
Bukti: `web/src/components/layout/sidebar/nav-main.tsx:86`, `web/src/components/events/admin/EventCard.tsx:86`, `EventDetailHeader.tsx:109`, `web/src/components/ui/input.tsx:9`, `textarea.tsx:10`.
Perbaikan: gunakan `text-muted-foreground` penuh. Gelapkan nilainya sedikit karena di atas `muted` baru 4,34:1.

**P4. Batas isian admin hampir tidak terlihat.** Kontrasnya 1,26:1 di tema terang dan 1,47:1 di tema gelap; batas minimum kontrol adalah 3:1. Halaman publik sudah benar di token (3,27:1), tetapi isian pendaftaran memakai `#c8d6d1` dengan 1,50:1.
Bukti: `web/src/styles.css:31,88`, `web/src/components/events/public/public-event-page.tsx:42-43`.

**P5. Warna tema acara bisa membuat tombol daftar tidak terbaca.** Penyelenggara dapat memilih hex apa pun, sedangkan teks tombol selalu putih. Kuning `#f5c542` menghasilkan 1,62:1 dan putih menghasilkan 1:1.
Bukti: `web/src/lib/event-customization.ts:22-29`, `server/internal/lib/eventcustom/eventcustom.go:32-41`, dipakai di `public-event-page.tsx:453`, `WaitlistJoinForm.tsx:109`, `ticket-view.tsx:112`, `FamilyTicketsView.tsx:115`.
Perbaikan: server menolak warna dengan kontras terhadap putih di bawah 4,5:1, dan formulir menjelaskan alasannya.

**P6. Bahasa dokumen salah dan teks Inggris muncul di layar berbahasa Indonesia.** Pembaca layar mengucapkan halaman admin dan login dengan aturan bahasa Inggris. Halaman Kategori, paginasi, dialog bawaan, pengatur tema, 404, dan galat masih berbahasa Inggris.
Bukti: `web/index.html:2`, `web/src/routes/(app)/master/categories/index.tsx:13`, `web/src/components/block/master/category/table.tsx:48-71`, `category/column.tsx:76-77`, `ui/data-grid-pagination.tsx:87,179,225,247`, `ui/data-grid-table-selection.tsx:25,43`, `block/common/row-column-action.tsx:35,46`, `simple-alert-dialog.tsx:33-34`, `theme-toggle.tsx:33,42`, `error-page.tsx:24`, `not-found-page.tsx:13`.

**P7. Tiga hijau dipakai untuk fungsi yang sama.** `Buat acara` memakai zamrud, sedangkan `Check-in` di layar yang sama memakai teal. Halaman acara publik memakai `#086451`, berbeda dari beranda. Mengganti warna merek di `styles.css` tidak akan mengubah sebagian besar halaman.
Bukti: `web/src/styles.css:161`, `EventCard.tsx:113,164`, `EventDetailHeader.tsx:131,166`, `app-sidebar.tsx:52`, `public-event-page.tsx:38-43`. Hex mentah terbanyak ada di `MemberSeriesDetail.tsx`, `public-event-page.tsx`, dan `PublicSeriesPage.tsx`. Hampir semuanya sudah punya padanan token, misalnya `#526c66` dengan `muted-foreground`.

## Temuan minor

**Sebaiknya diperbaiki**

1. **Target sentuh lapangan kecil.** Di ponsel 390px, semua 21 kontrol pada tab Check-in lebih pendek dari 44px. Ukuran ini masih di atas minimum 24px untuk tombol, tetapi menyulitkan petugas di pintu. Sumber: ukuran `sm` dan `md` di `ui/button.tsx`.
2. **Kepala `SectionCard` menempel ke tepi di ponsel.** Judul menyentuh batas atas dan tombol menyentuh garis bawah karena tidak ada padding vertikal. `block/common/section-card.tsx:22-27`.
3. **Kolom Aksi peserta tersembunyi di 1280px.** Tabel selebar 908px berada di wadah 860px tanpa petunjuk gulir. `attendees/AttendeeTable.tsx:270-290`.
4. **Dialog bawaan browser.** `RichTextEditor.tsx:56,60`, `series/SeriesPage.tsx:68`, `series/SeriesDetailPage.tsx:67`.
5. **Elemen HTML mentah menggantikan komponen.** 41 baris di 20 file, termasuk filter status di `attendees/AttendeeManager.tsx:220` yang berbeda dari select lain.
6. **Dua `<main>` bersarang di sebagian besar halaman admin.** `ui/sidebar.tsx:271` bersama `dashboard-page.tsx:46`, `EventDetailPage.tsx:97`, `settings-page.tsx:55`, dan lainnya.
7. **Heading melompat dari `h1` ke `h3`.** `ui/card.tsx:166` pada tab Ringkasan dan halaman data induk.
8. **Filter diberi peran tab tanpa panel.** Contoh `dashboard-page.tsx:97`, `EmailHistoryPage.tsx:144`, `EmailQueuePanel.tsx:43`. Gunakan `aria-pressed`.
9. **Tidak ada penanganan `prefers-reduced-motion`.** Tidak ditemukan di `web/src`.
10. **Font bergantung pada Google Fonts.** `styles.css:1`. Saat luring, termasuk di APK, huruf bisa jatuh ke `sans-serif`.
11. **Isian punya beberapa tampilan.** `Input` 36px, `TextField` 40px, `NumberInput` 40px dengan huruf mono dan ring berbeda (`number-input.tsx:52-59`), serta isian publik mentah.
12. **Dua belas file menulis tabel sendiri.** Padding dan gaya kepala berbeda, misalnya `WaitlistManager.tsx:99-105` dan `EventConsumptionPanel.tsx:41-47`.
13. **Pola memuat dan kosong tidak seragam.** Banyak daftar memakai teks `Memuat…` dan kotak putus-putus buatan sendiri, padahal `Skeleton` dan `EmptyState` tersedia. Contoh `dashboard-page.tsx:85-95`.

**Polesan**

14. **Kelas tanpa token.** `text-success` dan `text-info` di `ui/sonner.tsx:13`, `font-heading` di `ui/empty.tsx:62`, `bg-obsidian-black` di `block/form/submit.tsx:29`. `SubmitButton` belum dipakai, tetapi bila dipakai latar tombolnya hilang karena `tailwind-merge` membuang `bg-primary`.
15. **Dua set ikon.** Lucide di 68 file dan Tabler di 56 file; enam file memakai keduanya.
16. **Kartu bertumpuk dan aksen tambahan.** Laporan memakai indigo dan sky (`EventReportsPanel.tsx:175,195,219`), dan jumlah terdaftar tampil dua kali di tab Peserta.
17. **Istilah dan tanda baca.** `Perlu approval` di `EventCard.tsx:63` dan `EventDetailHeader.tsx:89`; `Menyimpan…` bercampur dengan `Menyimpan...`.
18. **Detail kecil.** Teks legal sekitar 100 karakter per baris (`legal/LegalPage.tsx:41`), tanggal Hijriah publik 4,49:1 (`public-event-page.tsx:92`), serta `IconBadge`, `HealthCard`, `SelectInput`, dan `Pagination` tidak diimpor di mana pun.

## Yang sudah baik

- Palet publik mencatat rasio kontras langsung di `styles.css:44-45`, dan portal Radix ikut memakai tema terang lewat `public-shell.tsx:104-115`.
- Beranda mempunyai karakter yang spesifik: zamrud tua, ornamen rosette tipis, tanggal Masehi dan Hijriah, serta bilah kuota dengan `role="progressbar"`.
- Kios check-in memakai teks, ikon, dan warna sekaligus (`CheckInKiosk.tsx:47-62`).
- Menu `•••` di kartu acara mengelompokkan aksi destruktif di bawah (`EventCardActionsMenu.tsx`).

## Hasil pemindai otomatis

| Pemeriksaan | Hasil |
| --- | --- |
| Sumber `web/src` | 2 temuan, keduanya warna indigo di satu baris |
| Enam tampilan publik | 2 sampai 6 temuan per tampilan; beranda 1 sampai 2 |
| Lima halaman admin, terang dan gelap | 2 sampai 10 temuan per tampilan; kontras, kartu bertumpuk, heading |

Pemindai sumber hampir bersih karena tidak menilai kesesuaian token. Sebagian besar temuan berasal dari tampilan yang dirender dan peninjauan kode.

Temuan yang saya anggap keliru: **cream-palette**, karena kanvas gading adalah keputusan merek pada commit `fd440a0`; **content-hidden-at-rest**, karena berasal dari panel TanStack Devtools di mode pengembangan; **pulsing-dot**, karena menandai pembaruan langsung.

## Isi DESIGN.md baru

- Token bernama dengan nilai yang sama seperti `styles.css`, untuk admin terang, admin gelap, dan publik.
- Tabel kontras terukur, peran tipografi, layout, radius, dan bayangan.
- Aturan pakai, state wajib per komponen, pola umpan balik, istilah, serta do/don't.
- Perintah pemeriksaan dengan angka dasar agar pelanggaran tidak bertambah.
- Setiap aturan yang belum didukung kode ditandai **[Usulan]**.

### Keputusan yang menunggu owner

1. Tetapkan `#1c6b45` sebagai satu-satunya hijau antarmuka, menggantikan teal dan `#086451`.
2. Setujui token status `success`, `warning`, dan `info`.
3. Setujui Lucide sebagai set ikon tunggal.
4. Setujui target 44px untuk layar check-in.
5. Setujui penolakan warna tema acara yang kontrasnya kurang.
6. Setujui arah kreatif "Serambi Masjid" atau ganti dengan nama lain.

## Tindak lanjut kode

| Urutan | Pekerjaan | Temuan | Perintah Impeccable |
| --- | --- | --- | --- |
| 1 | Perbaiki token `destructive-foreground` gelap, `input`, dan `muted-foreground`; hapus opasitas teks | P1, P3, P4 | `/impeccable colorize` |
| 2 | Tambahkan token status dan pindahkan `Badge` ke token itu | P2, 14 | `/impeccable colorize` |
| 3 | Validasi kontras warna tema di server dan formulir | P5 | `/impeccable harden` |
| 4 | Ubah `lang` menjadi `id` dan terjemahkan komponen bersama | P6, 17 | `/impeccable clarify` |
| 5 | Ganti teal di admin, lalu hex di halaman publik, satu fitur per PR | P7 | `/impeccable polish` |
| 6 | Perbesar kontrol check-in, perbaiki `SectionCard`, kolom Aksi, dan petunjuk gulir tab | 1, 2, 3 | `/impeccable adapt` |
| 7 | Ganti dialog browser dan elemen mentah; rapikan `<main>`, heading, dan peran filter | 4–8 | `/impeccable audit` |
| 8 | Tangani gerak tereduksi dan simpan font di aplikasi | 9, 10 | `/impeccable optimize` |
| 9 | Satukan tabel, isian, keadaan memuat, dan ikon | 11–13, 15 | `/impeccable extract` |
| 10 | Kurangi kartu bertumpuk, rapikan sisa kecil, lalu audit ulang | 16, 18 | `/impeccable polish` |

Setelah dokumen ini disetujui, tambahkan tautan ke `DESIGN.md` di bagian Frontend pada `AGENTS.md` agar agen dan kontributor membacanya.

Urutan 1 sampai 4 kecil dan berdampak luas karena menyentuh komponen bersama.

## Metode dan pemasangan

- Impeccable 4.13.24 dari `github.com/pbakaus/impeccable`, commit `b6ac55d`, disalin manual ke `.claude/skills/impeccable` sesuai README. Skrip peluncur dibaca sebelum dijalankan.
- Mesin pemindai 0.1.59 diunduh dari rilis resmi, diverifikasi dengan SHA-256, dan disimpan di `.claude/impeccable-home`. Jalankan dengan `IMPECCABLE_HOME` ke folder itu agar tidak diunduh ulang ke folder pengguna.
- `.claude` diabaikan Git, jadi pemasangan hanya ada di workspace ini dan tidak ikut commit. Hook otomatis tidak dipasang. Telemetri dimatikan.
- Aplikasi dijalankan dengan PostgreSQL sementara dan data `scripts/seed-prototype.sql`, lalu dimatikan. Tampilan diperiksa di 1280×800 dan 390×844.

## Yang tidak diperiksa

- Halaman member, tiket dan QR setelah mendaftar, seri publik, embed, Mode Kios, kamera, serta mode luring hanya ditinjau dari kode atau belum dilihat langsung.
- Pembaca layar, alur keyboard penuh, zoom 200%, perangkat fisik, Safari, Firefox, dan APK Tauri.
- Performa nyata seperti Lighthouse, ukuran bundel, dan jaringan lambat.
- Dialog, toast, dan state galat tidak dipicu satu per satu. Rasio kontrasnya dihitung dari token.
- PRODUCT.md belum ada. Persona dan arah kreatif karena itu masih usulan. Berkas pendamping `.impeccable/design.json` tidak dibuat karena tugas dibatasi pada dokumen.
