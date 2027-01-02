---
name: Eventin
description: Sistem desain web Eventin untuk halaman jamaah (publik) dan panel panitia (admin).
colors:
  primary: "#1c6b45"
  primary-foreground: "oklch(0.985 0 0)"
  background: "oklch(1 0 0)"
  foreground: "oklch(0.145 0 0)"
  card: "oklch(1 0 0)"
  secondary: "oklch(0.97 0 0)"
  secondary-foreground: "oklch(0.205 0 0)"
  muted: "oklch(0.97 0 0)"
  muted-foreground: "oklch(0.53 0 0)"
  accent: "#96d4b0"
  accent-foreground: "#0f4028"
  destructive: "#c2261f"
  destructive-foreground: "oklch(0.985 0 0)"
  destructive-soft: "#ffe2dd"
  success: "#1c6b45"
  success-soft: "#dcefe3"
  success-foreground: "#ffffff"
  warning: "#7d4a00"
  warning-soft: "#f7e6d6"
  warning-foreground: "#ffffff"
  info: "#185e87"
  info-soft: "#dcecf9"
  info-foreground: "#ffffff"
  border: "oklch(0.922 0 0)"
  input: "oklch(0.65 0 0)"
  ring: "#2e9663"
  dark-primary: "#5cb887"
  dark-primary-foreground: "#0f4028"
  dark-background: "oklch(0.145 0 0)"
  dark-foreground: "oklch(0.985 0 0)"
  dark-card: "oklch(0.205 0 0)"
  dark-popover: "oklch(0.269 0 0)"
  dark-muted: "oklch(0.269 0 0)"
  dark-muted-foreground: "oklch(0.708 0 0)"
  dark-accent: "#0f4028"
  dark-destructive: "oklch(0.704 0.191 22.216)"
  dark-destructive-foreground: "oklch(0.205 0 0)"
  dark-destructive-soft: "#580001"
  dark-success: "#92ceaa"
  dark-success-soft: "#00351e"
  dark-warning: "#e5b380"
  dark-warning-soft: "#402400"
  dark-info: "#90c5ec"
  dark-info-soft: "#002f49"
  dark-input: "oklch(0.56 0 0)"
  dark-ring: "#5cb887"
  public-background: "#faf9f4"
  public-foreground: "#163a35"
  public-card: "#ffffff"
  public-primary: "#1c6b45"
  public-primary-foreground: "#ffffff"
  public-primary-deep: "#0f4028"
  public-muted: "#f1eee4"
  public-muted-foreground: "#52665e"
  public-accent: "#e9f2ec"
  public-brass: "#866320"
  public-gold: "#caa65c"
  public-border: "#e4dfd0"
  public-input: "#7d8e86"
  public-ring: "#1c6b45"
typography:
  display:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "clamp(2.5rem, 5.6vw, 4.25rem)"
    fontWeight: 800
    lineHeight: 1.04
    letterSpacing: "-0.035em"
  section-public:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "clamp(1.75rem, 3vw, 2.25rem)"
    fontWeight: 800
    lineHeight: 1.15
    letterSpacing: "-0.03em"
  date:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "3rem"
    fontWeight: 800
    lineHeight: 1
    letterSpacing: "-0.035em"
  headline-public:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "1.875rem"
    fontWeight: 800
    lineHeight: 1.25
    letterSpacing: "-0.025em"
  headline:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "1.5rem"
    fontWeight: 600
    lineHeight: 1.333
    letterSpacing: "-0.025em"
  title:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.556
    letterSpacing: "-0.025em"
  body:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.429
  body-public:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.625
  label:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "0.875rem"
    fontWeight: 500
    lineHeight: 1
  caption:
    fontFamily: "'Nunito Sans', sans-serif"
    fontSize: "0.75rem"
    fontWeight: 400
    lineHeight: 1.333
rounded:
  sm: "6px"
  md: "8px"
  lg: "10px"
  xl: "14px"
  hero: "24px"
  full: "9999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-foreground}"
    typography: "{typography.label}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "0 12px"
  button-outline:
    backgroundColor: "{colors.background}"
    textColor: "{colors.accent-foreground}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "0 12px"
  button-destructive:
    backgroundColor: "{colors.destructive}"
    textColor: "{colors.destructive-foreground}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "0 12px"
  input:
    backgroundColor: "{colors.background}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.md}"
    height: "36px"
    padding: "0 12px"
  input-public:
    backgroundColor: "{colors.public-card}"
    textColor: "{colors.public-foreground}"
    rounded: "{rounded.lg}"
    height: "48px"
    padding: "0 16px"
  card:
    backgroundColor: "{colors.card}"
    textColor: "{colors.foreground}"
    rounded: "{rounded.xl}"
    padding: "20px"
  tabs-list:
    backgroundColor: "{colors.muted}"
    textColor: "{colors.muted-foreground}"
    rounded: "{rounded.lg}"
    height: "44px"
    padding: "4px"
---

# Design System: Eventin

Dokumen ini menjadi acuan tampilan untuk semua perubahan di `web/`. Sumber nilai token bawaan adalah `web/src/styles.css`, dan sumber aturan tema publik yang dapat dikustomisasi adalah `server/internal/lib/storefront/tokens.json`. Jika angka di sini berbeda dari file tersebut, file sumber yang berlaku dan dokumen ini harus diperbaiki.

**Cara membaca status aturan**

- **[Berlaku]** sudah terlihat di token, komponen bersama, atau `AGENTS.md`. Kode baru wajib mengikutinya.
- **[Usulan]** belum ada di kode dan menunggu persetujuan owner. Jangan menganggapnya sudah tersedia.

Pelanggaran yang sudah ada tercatat di [laporan review](docs/review-desain-2027-01-01.md). Kode baru tidak boleh menambah jumlahnya; lihat [Pemeriksaan](#pemeriksaan).

## Overview

**Creative North Star: "Event Agama Islam" [Berlaku]**

Eventin adalah platform acara keagamaan Islam: kajian, dauroh, dan tabligh. Jamaah datang untuk membaca agenda, mendaftar, lalu hadir. Halaman publik terasa hangat dan tenang dengan palet bawaan kanvas gading, tinta hijau tua, panel zamrud, dan aksen kuningan; palet ini dapat disesuaikan per situs melalui tema storefront. Panel panitia adalah meja kerja di balik acara: netral, padat, cepat dipindai, dan tetap memakai hijau zamrud. Keduanya memakai keluarga huruf yang sama.

| Permukaan | Tugas | Tema | Kepadatan |
| --- | --- | --- | --- |
| Publik: `/`, `/e/*`, `/s/*`, `/member`, halaman legal, embed | Membaca agenda, mendaftar, menunjukkan QR | Selalu terang lewat `.light-scope` (bawaan atau tema storefront tayang) | Longgar, target sentuh minimal 44px |
| Masuk: `/sign-in`, `/admin` | Masuk member dan panitia | Tanpa tema storefront tayang: mengikuti admin. Dengan tema tayang: selalu terang lewat `.light-scope`, tanpa pemilih tema, karena kontras tema hanya divalidasi di permukaan terang | Satu formulir |
| Admin: `/dashboard`, `/events/*`, `/series/*`, `/master/*`, `/settings`, `/system/*` | Mengelola acara dan peserta | Terang, gelap, sistem; bawaan gelap; aksen hijau terkunci | Padat, kontrol 32–36px |
| Operasional lapangan: tab Check-in dan Mode Kios | Memindai tiket di pintu, sering di bawah matahari | Mengikuti admin | Target sentuh 44px [Berlaku]: bungkus layar dengan `field-controls` |

**Key Characteristics:**

- Satu warna utama per situs untuk aksi utama: `primary` (bawaan zamrud; panel admin tetap hijau).
- Satu keluarga huruf: Nunito Sans, disajikan dari `web/src/assets/fonts`, bukan dari Google Fonts. Hierarki dibentuk ukuran dan ketebalan.
- Status selalu memakai teks; warna hanya memperkuat.
- Kedalaman berasal dari garis tepi dan perbedaan nada, bukan bayangan besar.

## Colors

Palet gading, tinta hijau, dan zamrud adalah **bawaan** untuk halaman publik (`.light-scope`). Penyelenggara dapat mengganti token tema publik tertentu lewat konfigurasi storefront (`server/internal/lib/storefront/tokens.json`), sedangkan panel admin selalu memakai abu-abu netral dengan hijau zamrud yang terkunci.

### Primary

- **Warna utama** (`primary`, bawaan zamrud): tombol utama, tautan, tab filter aktif, progres, centang. Di tema gelap admin nilainya menjadi `dark-primary` dengan teks `dark-primary-foreground`.
- **Warna utama tua** (`public-primary-deep`, bawaan zamrud tua): panel hero dan logo publik. Token ini hanya ada di `.light-scope`; jangan dipakai di admin.

### Secondary

- **Kuningan** (`public-brass`, bawaan `#866320`): teks atau ikon aksen kecil di halaman publik.
- **Emas** (`public-gold`, bawaan `#caa65c`): garis hias dan ring fokus di atas `primary-deep`. Kontrasnya hanya 2,18:1 di atas gading bawaan, jadi tidak boleh menjadi teks atau ikon bermakna di sana.

### Neutral

- **Latar, kartu, popover** (`background`, `card`, `popover`): tiga lapisan permukaan.
- **Teks utama** (`foreground`) dan **teks sekunder** (`muted-foreground`).
- **Garis** (`border`) untuk pemisah; **garis kontrol** (`input`) untuk batas isian.

### Kontras terukur

| Pasangan | Terang | Gelap | Publik | Ambang |
| --- | --- | --- | --- | --- |
| `foreground` / `background` | 19,79 | 18,96 | 11,78 | 4,5 |
| `muted-foreground` / `background` | 5,25 | 7,63 | 5,82 | 4,5 |
| `muted-foreground` / `muted` | 4,82 | 5,83 | 5,29 | 4,5 |
| `primary-foreground` / `primary` | 6,21 | 4,85 | 6,48 | 4,5 |
| `destructive-foreground` / `destructive` | 5,58 | 6,21 | 5,58 | 4,5 |
| `input` / `background` | 3,23 | 4,24 | 3,27 | 3 |
| `ring` / `background` | 3,71 | 8,16 | 6,15 | 3 |

Pasangan bawaan ini dijaga oleh `web/src/lib/design-tokens.test.ts`, yang membaca `styles.css` langsung.

### Aturan tema storefront

Token publik yang dapat diubah, nilai bawaan, kelompok warna, dan seluruh pasangan kontras diatur terpusat di `server/internal/lib/storefront/tokens.json`. Tema tayang disuntikkan ke `<head>` lewat selector `html .light-scope` sejak byte HTML pertama agar tidak terjadi kedip warna bawaan.

**Kelompok pastel dan solid (OKLCH):**

| Kelompok | Token | Batas terukur |
| --- | --- | --- |
| Permukaan halaman | `background`, `card` | `L ≥ 0,94` dan `C ≤ 0,03` |
| Pastel | `muted`, `accent` | `L ≥ 0,90` dan `C ≤ 0,05` |
| Solid | `primary`, `primary_deep` | `L` antara `0,20` dan `0,60`; selalu buram (hex 6 digit) |

**Pasangan kontras wajib (WCAG):**

| Teks atau elemen | Di atas | Minimum |
| --- | --- | --- |
| `foreground` | `background`, `card`, `muted`, `accent`, `success_soft`, `info_soft`, `warning_soft` | 4,5:1 |
| `muted_foreground`, `primary`, `accent_foreground` | `background`, `card`, `muted`, `accent` | 4,5:1 |
| `primary_foreground` (putih terkunci) | `primary`, `primary_deep`, `primary` 90% di atas `background`/`card` | 4,5:1 |
| `primary_foreground` 80% | `primary_deep` | 4,5:1 |
| `accent` | `primary_deep` | 4,5:1 |
| `brass`, `success`, `warning`, `info` | `background`, `card` | 4,5:1 |
| `destructive` | `background`, `card`, `muted` | 4,5:1 |
| `ring` | `background`, `card`, `muted` | 3:1 |
| `input` | `background`, `card` | 3:1 |
| `gold` | `primary_deep` | 3:1 |

**Terkunci:** warna status (`success`, `warning`, `info`, `destructive` beserta `-soft` dan `-foreground`), teks putih di atas warna utama (`primary_foreground: #ffffff`), token turunan (`card_foreground`, `popover`, `popover_foreground`, `secondary`, `secondary_foreground`), dan tema admin tidak dapat diubah oleh tema storefront.

### Warna status

Setiap status punya tiga token [Berlaku]. Token polos menjadi teks di atas pasangan `-soft`, atau isian pekat di bawah teks `-foreground`.

| Arti | Badge | Token |
| --- | --- | --- |
| Berhasil, hadir, terbit | `variant="success"` | `success`, `success-soft`, `success-foreground` |
| Perlu perhatian, penuh, menunggu | `variant="warning"` | `warning`, `warning-soft`, `warning-foreground` |
| Gagal, dibatalkan, dicabut | `variant="destructive"` | `destructive`, `destructive-soft`, `destructive-foreground` |
| Informasi | `variant="info"` | `info`, `info-soft`, `info-foreground` |
| Netral, draf, ditutup | `variant="secondary"` | `secondary`, `secondary-foreground` |

Badge status memakai `appearance="light"`. `success` sama dengan `primary` supaya tidak ada hijau kedua. Semua pasangan minimal 4,5:1 di ketiga cakupan dan dijaga oleh tes token.

### Named Rules

**Satu warna utama per situs (dulu One Green Rule).** [Berlaku] Aksi utama memakai `bg-primary`. Halaman publik memakai satu warna `primary` per situs (bawaan zamrud, dapat diubah lewat tema storefront). Panel admin tetap hijau zamrud. `teal-*`, `emerald-*`, dan `#086451` tidak dipakai untuk antarmuka baru. Uji: tidak ada dua warna utama berbeda pada tombol di satu layar.

**The Token Only Rule.** [Berlaku] Tidak ada hex atau warna palet Tailwind di `className`. Pengecualian: `bg-white` di belakang QR, overlay foto, dan warna tema acara dari data.

**The Full Ink Rule.** [Berlaku] Jangan menurunkan opasitas `muted-foreground` untuk teks. Nilai penuhnya sudah mendekati ambang, jadi pudar sedikit saja membuatnya gagal.

**The Event Color Rule.** Warna bawaan acara mengikuti `primary` situs. Warna kustom acara berasal dari penyelenggara lewat `resolveThemeColor()` dan hanya mewarnai tombol serta tautan acara. [Berlaku] Server dan formulir menolak warna yang kontrasnya terhadap putih di bawah 4,5:1 karena `primary_foreground` terkunci putih. Acara lama dengan warna seperti itu tampil dengan warna bawaan sampai penyelenggara menggantinya.

## Typography

**Display, Body, Label:** Nunito Sans dengan cadangan `sans-serif`, dari `--font-sans`.
**Mono:** `font-mono` bawaan Tailwind, hanya untuk kode tiket, kode undangan, dan nilai hex.

### Hierarchy

| Peran | Kelas | Dipakai untuk |
| --- | --- | --- |
| Display | `text-display` | Judul hero beranda, satu per situs; nama di atas 32 karakter turun ke `text-section` |
| Bagian publik | `text-section` | `h2` bagian beranda, misalnya `Agenda acara` |
| Tanggal | `text-date tabular-nums` | Angka hari di `EventDateTile` |
| Headline publik | `text-3xl sm:text-4xl font-extrabold tracking-tight` | `h1` halaman publik |
| Headline admin | `text-2xl sm:text-3xl font-semibold tracking-tight` | `h1` halaman admin |
| Title | `text-lg font-semibold tracking-tight` | Judul kartu dan bagian |
| Angka ringkasan | `text-xl font-semibold tabular-nums` | Metrik kartu |
| Body admin | `text-sm` | Isi, tabel, isian |
| Body publik | `text-base leading-relaxed` | Deskripsi dan isian jamaah |
| Caption | `text-xs text-muted-foreground` | Metadata dan bantuan |

Token `text-display`, `text-section`, dan `text-date` sudah membawa tinggi baris, jarak huruf, dan ketebalan. Pakai di `className` biasa, bukan lewat `cn()`, karena `tailwind-merge` tidak mengenal nama ini.

### Named Rules

**The Three Weights Rule.** [Berlaku untuk kode baru] Admin memakai 400, 500, dan 600. Publik menambah 700 dan 800. `font-black` hanya untuk nama aplikasi di header publik.

**The Twelve Pixel Floor.** [Berlaku] Teks bermakna minimal 12px (`text-xs`), termasuk `Badge` dan label grafik.

**The Aligned Digits Rule.** [Berlaku] Angka yang dibandingkan, jam, dan kuota memakai `tabular-nums`; kolom angka rata kanan.

**The Reading Measure Rule.** [Berlaku] Paragraf panjang dibatasi `max-w-prose`, seperti pada halaman privasi dan ketentuan.

## Layout

| Elemen | Nilai |
| --- | --- |
| Halaman admin | `mx-auto grid w-full max-w-6xl min-w-0 gap-6 py-3 md:px-5 md:py-6` |
| Pengaturan | `max-w-5xl` |
| Dokumentasi | `max-w-7xl` dengan kolom samping |
| Halaman publik | `mx-auto max-w-6xl px-5 pb-16 md:px-10` |
| Sidebar | 19rem, header lengket 56px |
| Breakpoint | Tailwind: `sm` 640, `md` 768, `lg` 1024, `xl` 1280 |

Irama jarak [Berlaku]: `gap-2` antar kontrol, `gap-3` atau `gap-4` di dalam kelompok, `gap-6` antar bagian. Isi kartu `p-4` di ponsel dan `p-5` di desktop.

Beranda memakai jarak lebih lega [Berlaku]: `mt-16 sm:mt-24` antar bagian, `mb-6` di bawah judul bagian, dan kisi dua kolom mulai `lg` dengan `gap-5 lg:gap-6`. Kartu terakhir yang ganjil mengisi dua kolom agar kisi tidak berlubang.

- Mulai dari 390px. Tidak boleh ada gulir horizontal pada halaman; hanya tabel yang boleh menggulir di wadahnya.
- Satu `<main>` per halaman. `SidebarInset` sudah merender `<main>`, jadi halaman admin memakai `<div>` atau `<section>`.
- Urutan heading tidak melompat: `h1`, `h2`, `h3`. `CardTitle` merender `h3`; isi `as="h2"` bila kartu berada langsung di bawah `h1`.
- Hindari kartu berbatas di dalam kartu berbatas. Gunakan pemisah, `bg-muted`, atau jarak.

## Elevation & Depth

Sistem ini nyaris datar. Permukaan dipisahkan oleh `border` dan nada latar.

- **Kartu, tombol, isian** (`shadow-xs`): bayangan halus bawaan komponen.
- **Popover dan select** (`shadow-md shadow-black/5`).
- **Dialog dan toast** (`shadow-lg`).

**The Quiet Surface Rule.** [Berlaku] Jangan menambah bayangan di luar tiga tingkat ini, termasuk saat hover kartu. Blur hanya dipakai pada overlay dialog.

## Shapes

| Bentuk | Radius | Dipakai untuk |
| --- | --- | --- |
| `rounded-sm` | 6px | Item menu, badge kecil |
| `rounded-md` | 8px | Tombol, isian, tab aktif |
| `rounded-lg` | 10px | Daftar tab, peringatan, dialog |
| `rounded-xl` | 14px | Kartu, wadah tabel, panel |
| `rounded-3xl` | 24px | Hero dan banner publik saja |
| `rounded-full` | penuh | Chip filter publik, progres, avatar, titik status |

Elemen anak tidak boleh lebih bulat daripada wadahnya. Garis tepi 1px; garis putus-putus hanya untuk area unggah.

## Components

Ambil komponen dari `@/components/ui/*`. Komposisi lintas fitur ada di `@/components/block/*`. Jangan membuat ulang dengan elemen HTML mentah.

### State wajib

Komponen belum selesai sebelum setiap state pada barisnya tersedia dan diperiksa di tema terang serta gelap. Halaman publik cukup diperiksa di tema terang.

| Komponen | State wajib |
| --- | --- |
| Tombol | default, hover, focus-visible, disabled, pending dengan label proses |
| Isian, textarea, select | kosong, terisi, focus-visible, disabled, invalid dengan pesan |
| Checkbox, switch, radio | nyala, mati, focus-visible, disabled; indeterminate untuk pilih semua |
| Tab | default, hover, aktif, focus-visible; tetap terjangkau di 390px |
| Daftar dan tabel | memuat, kosong, hasil filter kosong, galat dengan coba lagi, terisi, data panjang |
| Dialog formulir | terbuka, menyimpan, galat server tanpa menghapus isian, sukses |
| Konfirmasi destruktif | terbuka, memproses, gagal |
| Kartu acara | tiap status acara, penuh, tanpa peserta, judul panjang |
| Hasil check-in | siap, memproses, diterima, sudah dipakai, ditolak, luring |
| Halaman | memuat, galat, tidak ditemukan, tanpa izin |

### Buttons

Tombol tegas dan ringkas, dengan satu aksi utama per area.

- **Varian:** `primary` untuk aksi utama, `outline` untuk aksi pendamping, `ghost` untuk ikon dan aksi ringan, `destructive` untuk konfirmasi hapus.
- **Ukuran:** `md` 36px sebagai bawaan; `sm` 32px untuk baris tabel dan toolbar; `lg` 40px untuk formulir. Di halaman publik tambahkan `min-h-11`, seperti pada hero dan chip filter.
- **Fokus:** ring 2px `ring` dengan offset. Jangan menghapusnya.
- **Pending:** nonaktifkan tombol, tampilkan label proses, misalnya `Menyimpan…`.
- **Ikon saja:** wajib `aria-label` berbahasa Indonesia.
- **Lebih dari dua aksi:** tampilkan 1–2 aksi dan pindahkan sisanya ke menu `•••`. Aksi destruktif berada di kelompok paling bawah.
- Jangan menimpa warna tombol lewat `className`.

### Inputs / Fields

- **Formulir admin:** `useAppForm` dengan `TextField`, `SelectField`, `NumberField`, atau `PasswordField`. `useTextForm` untuk input teks dengan validasi HTML.
- **Ukuran:** 36px (`md`) di toolbar dan 40px (`lg`) di formulir. Formulir publik memakai `Input variant="xl"` dan `SelectTrigger size="xl"` setinggi 48px dengan teks 16px agar iOS tidak memperbesar halaman [Berlaku].
- **Label:** selalu terlihat di atas isian. Placeholder hanya contoh.
- **Wajib dan opsional:** tandai `*` untuk wajib atau tulis `(opsional)`.
- **Galat:** `aria-invalid`, pesan `FieldError` di bawah isian, dan nilai tetap tersimpan.
- **Batas isian:** minimal 3:1 lewat token `input`, termasuk saat `aria-invalid`. [Berlaku]

### Cards / Containers

- **Bawaan:** `Card` dengan `CardHeader`, `CardTitle`, `CardContent`. `SectionCard` untuk bagian halaman dengan toolbar.
- **Tanpa kartu di dalam kartu:** [Berlaku] pisahkan bagian dengan `border-t` dan daftar dengan `divide-y`. Kotak di dalam kartu hanya untuk pratinjau, area unggah atau pindai, dan peringatan.
- Kartu acara admin menempatkan status, judul, waktu, lokasi, metrik, lalu aksi.
- **Kartu acara publik** [Berlaku]: lembar tanggal (`EventDateTile`) berisi hari, tanggal Masehi, tanggal Hijriah, dan status; lalu judul, jam, lokasi, pemateri; lalu garis tipis dengan HTM dan kuota. Lembar tanggal berada di atas pada ponsel dan di kiri mulai `sm`.
- **Tanggal Hijriah** [Berlaku] memakai `HijriDate` di kartu acara, panel acara terdekat, dan fakta acara: garis tipis `foreground/25`, label `Hijriah` 12px, lalu tanggalnya 14px tebal. Teks dari data tampil utuh, tidak dihitung ulang atau dipecah. Tanpa tanggal Hijriah, garis dan labelnya tidak dirender.
- **Warna lembar tanggal** mengikuti status lewat token `-soft`: `success-soft` terbuka, `info-soft` segera dibuka, `warning-soft` penuh, `muted` ditutup. Teks status tetap tertulis di dalamnya. Warna ini solid, tanpa gradasi.
- **Hero beranda**: identitas penyelenggara di atas, acara terdekat yang bisa didaftari menyatu di bawahnya dengan satu tombol utama. Selama memuat, `NextEventSkeleton` menahan ruangnya.
- **Arsip "Sudah berlalu"** [Berlaku]: judul `text-section` dengan jumlah acara, lalu tiga acara terakhir sebagai baris padat di satu panel `bg-muted` tanpa bayangan. Isinya tanggal Masehi, Hijriah (`HijriDate compact`), judul, tempat, dan status berwarna `muted-foreground`, supaya tidak bersaing dengan acara mendatang. Tombol `Tampilkan semua` hanya muncul bila ada lebih dari tiga acara. Status acara yang pendaftarannya ditutup ditulis `Selesai`.
- **Kajian berseri** memakai permukaan `bg-muted` tanpa garis supaya berbeda dari kartu acara.
- Hover kartu publik hanya mengubah warna garis atau permukaan dan judul.
- Seluruh kartu publik dapat diklik lewat tautan judul; ring fokus mengelilingi kartu.

### Badges

- Gunakan `appearance="light"` untuk status dan `variant="outline"` untuk atribut seperti Ikhwan, Akhwat, atau Keluarga.
- Pemetaan status ke label dan varian berada di satu modul per domain, seperti `event-display.ts` dan `series-display.ts`. Jangan menulis kelas warna di komponen.

### Tables

- **Data induk:** `ReactTable` dari `block/common/react-table`.
- **Tabel lain:** [Berlaku] `ui/table` (`Table`, `TableHeader`, `TableRow`, `TableHead`, `TableBody`, `TableCell`). Padding, kepala, dan pemisah sudah diatur di sana. Isi `min-w-*` bila kolomnya banyak agar tabel bergulir, bukan menyempit.
- Kolom aksi harus terlihat tanpa menggulir pada 1280px, atau dibuat lengket dengan prop `sticky` pada `TableHead` dan `TableCell` [Berlaku].

### Dialogs

- Formulir pendek memakai `Dialog`. Konfirmasi memakai `SimpleAlertDialog` atau `AlertDialog`.
- `window.confirm`, `window.alert`, dan `window.prompt` tidak dipakai.
- Judul menyebut objek dan isi menjelaskan akibat: `Hapus lokasi ini?`, lalu apa yang tetap tersimpan.
- Tombol konfirmasi memakai kata kerja yang sama dengan judul, misalnya `Hapus`, bukan `Lanjutkan` atau `OK`.

### Navigation

- Sidebar dikelompokkan menurut tugas. Judul halaman, breadcrumb, dan menu memakai istilah yang sama.
- Tab utama memakai `Tabs`. Jika tab dapat melewati lebar layar, bungkus `TabsList` dengan `TabsScroller`; tepi yang masih menyembunyikan tab memudar [Berlaku].
- Filter dan pilihan satu dari beberapa memakai `FilterButtons` (`aria-pressed`); `role="tab"` hanya untuk tab yang mempunyai panel.

### Feedback

| Kebutuhan | Pola |
| --- | --- |
| Hasil aksi singkat | `toast.success` atau `toast.error` |
| Galat pemuatan | `role="alert"`, penyebab, dan tombol `Coba lagi` |
| Memuat daftar | `LoadingState` dengan label untuk pembaca layar [Berlaku]; `Skeleton` seukuran isi bila bentuknya khusus |
| Kosong | `EmptyState` dengan judul, penjelasan, dan satu aksi; `framed` bila berada di dalam panel [Berlaku] |
| Peringatan yang perlu tetap terlihat | Blok `rounded-lg border` di dalam halaman, bukan toast |

### Icons

[Berlaku] Set ikon tunggal adalah Lucide, sesuai `components.json`, dengan stroke 2. Ukuran 16px di kontrol, 14px di metadata, dan 40px di keadaan kosong. Logo Google di halaman masuk adalah SVG sendiri karena Lucide tidak menyediakan logo merek.

[Berlaku] Logo situs ditampilkan lewat `SiteLogo` (`@/components/block/common/site-logo`), yang memakai tanda bawaan bila logo belum diunggah. Tetapkan batas tinggi dan lebar di pemanggil, misalnya `h-11 max-w-44` di kepala situs pada 390px. Teks alt mengikuti nama situs, atau kosong bila nama sudah tertulis di sebelahnya. Di tema gelap, logo mendapat alas putih.

[Berlaku] Gambar beranda, halaman masuk, dan acara tanpa banner memakai `heroImage` (`@/lib/hero-image`). Hasil kosong berarti gambar dimatikan: tata letak harus tetap utuh tanpa gambar, di atas warna `primary-deep`. Unggahan bisa potret atau sangat lebar, jadi wadahnya yang menentukan ukuran dan gambar dipotong dengan `object-cover`.

[Berlaku] Poster atau banner acara (`banner_url`) selalu tampil utuh lewat `EventPoster`: `object-contain` di bingkai `bg-muted` setinggi 288px (384px mulai `sm`), di antara judul dan fakta acara. Tinggi bingkai tetap supaya tata letak tidak melompat saat gambar dimuat. Menekannya membuka `Dialog` berisi gambar yang lebih besar. Jangan menaruh teks atau lapisan warna di atas poster, dan jangan memakainya sebagai latar; kepala halaman acara berposter memakai `primary-deep` polos.

[Berlaku] Di bawah `lg`, `SignupJump` berada tepat di bawah judul halaman acara dan membawa pengunjung ke panel tiket. Tombol ini hanya tampil selama panel berisi formulir bertanda `data-signup-form`, dan tidak boleh mengubah hash URL karena hash membawa token tiket.

### Motion

- Gerak hanya menjelaskan perubahan state. Warna dan bayangan memakai transisi bawaan; dialog 200ms.
- `animate-spin` untuk proses, `animate-pulse` untuk skeleton. Hindari animasi dekoratif.
- [Berlaku] Di `prefers-reduced-motion`, `styles.css` menghilangkan zoom, slide, dan perubahan ukuran. Perubahan opasitas singkat serta indikator proses tetap berjalan.

### Teks antarmuka

- [Berlaku] Dokumen memakai `lang="id"` dan seluruh antarmuka berbahasa Indonesia, termasuk label pembaca layar, dialog, paginasi, dan halaman galat. Sapaan: `Anda`.
- Istilah tetap: acara, peserta (dalam acara), jamaah (lintas acara dan publik), panitia, petugas, gerbang, sesi, pertemuan (dalam seri), check-in.
- Gunakan `persetujuan`, bukan `approval`. Gunakan elipsis `…`, bukan tiga titik.
- Tombol memakai kata kerja dan objek: `Tambah peserta`, `Simpan perubahan`.
- Galat menyebut masalah dan langkah berikutnya: `Acara gagal dimuat. Periksa koneksi internet Anda.`
- Tanggal Masehi lebih dahulu, Hijriah sesudahnya. Jam selalu menyertakan zona waktu.

## Do's and Don'ts

### Do:

- **Do** pakai `bg-primary text-primary-foreground` lewat `<Button>` untuk aksi utama.
- **Do** pasangkan status berwarna dengan teks, dan tambahkan ikon pada hasil check-in.
- **Do** sediakan target 44px di halaman publik; batas minimum mutlak 24px.
- **Do** periksa setiap layar admin di terang, gelap, dan 390px.
- **Do** gunakan `EmptyState`, `Skeleton`, dan `SimpleAlertDialog` yang sudah ada.
- **Do** tambahkan token ke `styles.css` untuk ketiga cakupan sebelum memakai warna baru.

### Don't:

- **Don't** menulis `bg-teal-800`, `text-[#526c66]`, atau warna mentah lain. Gunakan `bg-primary` dan `text-muted-foreground`.
- **Don't** memakai kelas token yang tidak terdaftar, seperti `font-heading` atau `bg-obsidian-black`. Tailwind tidak menghasilkan CSS untuk kelas itu.
- **Don't** menurunkan opasitas teks sekunder.
- **Don't** memakai `<select>`, `<button>`, `<input>`, atau `<textarea>` mentah di luar `components/ui`, kecuali input berkas tersembunyi dan pemilih warna.
- **Don't** menaruh kartu di dalam kartu.
- **Don't** memakai indigo, violet, atau sky sebagai aksen baru.
- **Don't** menambah kicker huruf besar di atas judul, teks bergradasi, atau garis tebal satu sisi pada kartu.

## Pemeriksaan

Jalankan dari akar repo. Setiap PR yang menurunkan angka ini memperbarui angka dasarnya. Hasil baru tidak boleh lebih besar.

```sh
# Hex mentah di className
git grep -ohE '\[#[0-9a-fA-F]{3,6}\]' -- 'web/src/*.tsx' | wc -l            # dasar: 0

# Utilitas warna palet Tailwind
git grep -ohE '\b(bg|text|border|ring|from|to|via|fill|stroke|divide|outline)-(slate|gray|zinc|neutral|stone|red|orange|amber|yellow|lime|green|emerald|teal|cyan|sky|blue|indigo|violet|purple|fuchsia|pink|rose)-[0-9]+' -- 'web/src/*.tsx' | wc -l   # dasar: 0

# Dialog bawaan browser
git grep -nE 'window\.(confirm|alert|prompt)' -- 'web/src/*.tsx' | wc -l     # dasar: 0

# Teks sekunder yang dipudarkan
git grep -nE 'text-muted-foreground/[0-9]+' -- 'web/src/*.tsx' | wc -l        # dasar: 0
```

Sebelum menyerahkan perubahan UI:

- [ ] Semua state wajib tersedia.
- [ ] Terang, gelap, dan 390px sudah dilihat langsung.
- [ ] Alur utama selesai dengan keyboard dan fokus selalu terlihat.
- [ ] Teks minimal 4,5:1; batas kontrol dan ring minimal 3:1.
- [ ] Teks berbahasa Indonesia dan memakai istilah tetap.
- [ ] `make check` lulus.
