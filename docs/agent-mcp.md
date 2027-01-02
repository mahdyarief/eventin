# Panduan Agent AI & MCP Eventin

Eventin menyediakan server **MCP (Model Context Protocol)** bawaan di endpoint `/mcp` (transport **Streamable HTTP**) agar agent AI dapat membaca acara, membuat acara draf, mengubah isi dan poster acara, mengubah draf tema warna dan SEO halaman publik, membuat tautan pratinjau, menerbitkan, memulihkan, serta mengekspor/mengimpor tampilan melalui kunci API.

**Satu instalasi untuk satu penyelenggara.** Semua tool MCP memanggil endpoint REST internal secara langsung menggunakan `FiberCaller` sehingga aturan otorisasi, validasi warna, audit, dan format pesan galat sama persis dengan REST API.

---

## 1. Membuat Kunci API

1. Masuk ke panel admin (`/admin`) menggunakan akun yang memiliki izin `settings.manage` (biasanya Super User).
2. Buka **Pengaturan** (`/settings`), lalu gulir ke bagian **Kunci API**.
3. Klik **Buat kunci**.
4. Isi **Nama** kunci (contoh: `Agent Desain`), lalu pilih **Hak (scope)** sesuai kebutuhan:
   - **`events.view` (Lihat acara):** membaca daftar dan detail acara, termasuk draf. Data peserta tidak termasuk.
   - **`events.edit` (Buat dan ubah draf acara):** membuat acara draf, mengubah isinya, serta memasang dan menghapus posternya. Membuat acara juga membutuhkan izin `events.create` pada pembuat kunci. Kunci ini tidak dapat mengubah acara yang bukan draf.
   - **`events.edit_published` (Ubah acara terbit):** bersama `events.edit`, mengubah isi dan poster acara yang sudah terbit, ditutup, dibatalkan, atau diarsipkan. Tanpa `events.edit`, hak ini tidak berguna.
   - **`storefront.edit` (Ubah draf tampilan):** membaca konfigurasi storefront, mengubah draf tema/SEO, membuang draf, membuat tautan pratinjau, melihat riwayat revisi, serta ekspor/impor dokumen.
   - **`storefront.publish` (Terbitkan tampilan):** menerbitkan draf, memulihkan (rollback) tampilan, dan mengubah identitas situs (`app_name`, `name`, `description`, `contact`, logo, dan ikon). Perubahan langsung terlihat pengunjung; nama situs juga dipakai di email.
5. Pilih **Masa berlaku**:
   - **30 hari**, **90 hari**, **365 hari**, atau **Tanggal tertentu**.
   - **Tanpa kedaluwarsa:** akan menampilkan peringatan keamanan dan badge **Tanpa kedaluwarsa** di daftar kunci. Gunakan hanya bila benar-benar diperlukan dan cabut begitu tidak dipakai.
6. Klik **Buat kunci**, lalu langsung salin **Kunci API** (`evk_...`) dan **Alamat MCP** (`https://domain-anda.id/mcp`). Kunci mentah hanya ditampilkan satu kali.

### Aturan hak kunci dan akses akun

- **Hak efektif kunci API = scope kunci irisan izin pembuatnya saat ini.** Jika izin pembuat dicabut, kunci langsung kehilangan hak yang terkait. Jika akun pembuat dinonaktifkan, seluruh permintaan dengan kunci itu ditolak dengan HTTP **403** (`Akun Anda dinonaktifkan.`). Flag `IsSuperuser` selalu `false` untuk kunci API.
- **Jangkauan acara sama dengan pembuatnya.** Bila pembuat kunci punya izin `events.view`, kunci `events.edit` menjangkau semua acara. Bila tidak, kunci hanya menjangkau acara tempat pembuatnya ditugaskan.
- Kunci yang dibuat sebelum kedua hak acara ini ada tidak mendapatkannya. Buat kunci baru untuk memakainya.
- **Menerbitkan, menarik, menutup, membatalkan, mengarsipkan, dan menghapus acara tidak dapat dilakukan dengan kunci API.** Lakukan dari panel.
- Di panel, `events.edit` tetap cukup untuk mengubah acara terbit. `events.edit_published` hanya membatasi kunci API.
- Izin `settings.manage` **tidak pernah** dapat diberikan sebagai scope kunci API, sehingga agent tidak bisa membuat/mencabut kunci, mengelola pengguna, atau mengubah peran.
- Autentikasi di `/mcp` hanya menerima header `X-API-Key`. Cookie sesi, bearer token, maupun permintaan anonim selalu ditolak dengan HTTP **401**. Payload batch JSON-RPC array juga ditolak dengan HTTP **400**.
- Akun admin yang **hanya** memiliki izin `storefront.edit` dan/atau `storefront.publish` (tanpa akses acara maupun `settings.manage`) dibatasi hanya dapat membuka **Pengaturan** (`/settings`) bagian tampilan. **Riwayat tampilan** membutuhkan `storefront.edit`; akun yang hanya punya `storefront.publish` hanya melihat pemberitahuan bahwa izin itu belum dimiliki.

---

## 2. Menyambungkan Klien MCP

### Claude Code

Tambahkan server MCP Eventin dengan transport HTTP dan header `X-API-Key`:

```sh
claude mcp add --transport http eventin https://acara.contoh.id/mcp \
  --header "X-API-Key: evk_GANTI_DENGAN_KUNCI_ANDA"
```

Setelah tersambung, periksa dengan `/mcp` di Claude Code bahwa daftar tool Eventin muncul dan panggil `get_installation_info` untuk memastikan `scopes`, `capabilities`, dan `storefront_schema_version` terbaca.

### Connector Claude (atau klien MCP HTTP lain)

Pada pengaturan MCP/connector yang mendukung **Streamable HTTP**:

- **URL Server MCP:** `https://acara.contoh.id/mcp`
- **Header autentikasi:** `X-API-Key: evk_GANTI_DENGAN_KUNCI_ANDA`
- **Format transport:** Streamable HTTP (bukan SSE lama, bukan `Authorization: Bearer`)

> Simpan kunci API di pengelola rahasia atau konfigurasi lokal klien. Jangan pernah menuliskannya di repositori Git, tangkapan layar, atau log publik.

---

## 3. Daftar Tool MCP

Tool baca diberi annotation `readOnlyHint: true`. Tool yang langsung memengaruhi halaman publik atau membuang draf diberi `destructiveHint: true`.

### Tahap 0 (informasi & acara)

| Tool | Masukan | Keluaran | Scope | Hint |
| --- | --- | --- | --- | --- |
| `get_installation_info` | – | `version`, `commit`, `storefront_schema_version`, `capabilities[]`, `scopes[]`, `key_expires_at` (`null` = tanpa kedaluwarsa) | Kunci sah | Baca |
| `get_site_identity` | – | `app_name`, `name`, `description`, `contact`, serta `logo_url`, `icon_url`, `hero_url`, dan `hero_hidden` bila dipasang | Kunci sah | Baca |
| `list_events` | `status?`, `query?` (≤100 karakter), `limit?` (1–50, bawaan 20) | `events[]` (`id`, `slug`, `title`, `status`, `starts_at`, `timezone`, `location`, `url`), `total` | `events.view` | Baca |
| `get_event` | `event_id` (UUID) | Semua isian yang dapat diubah `update_event`, ditambah `id`, `status`, `version`, `url`, `banner_url` | `events.view` | Baca |

### Acara (tulis)

| Tool | Masukan | Keluaran | Scope | Hint |
| --- | --- | --- | --- | --- |
| `create_event` | `slug`, `title`, `location`, `starts_at`, `timezone`, `registration_opens_at`, `registration_closes_at`, `capacity`, dan isian lain yang diperlukan | Sama dengan `get_event`; `status` selalu `draft` | `events.edit` | Buat draf |
| `update_event` | `event_id`, `expected_version?`, dan minimal satu isian acara | Sama dengan `get_event` | `events.edit`; selain draf: + `events.edit_published` | Destruktif |
| `upload_event_image` | `event_id`, `image_base64` | Sama dengan `get_event` | `events.edit`; selain draf: + `events.edit_published` | Destruktif |
| `delete_event_image` | `event_id` | Sama dengan `get_event` | `events.edit`; selain draf: + `events.edit_published` | Destruktif |

Tool ini memanggil rute yang dipakai panel: `POST /api/v1/events`, `PATCH /api/v1/events/:id`, serta `POST` dan `DELETE /api/v1/events/:id/banner`. Aturan validasi dan pesannya sama.

- **Isian yang tidak dikirim tidak berubah.** `null` hanya diterima untuk `speaker_id`, `location_id`, `ikhwan_capacity`, dan `akhwat_capacity`. `extra_links` mengganti seluruh daftar.
- **Status tidak dapat diubah.** Skema tool menolak `status`, dan REST menjawab **403** bila kunci mengirim status lain.
- **Batas tanggal.** Waktu mulai, buka, dan tutup pendaftaran harus jatuh di tahun 2000–2100 setelah diubah ke UTC. Di luar itu dijawab **400** dengan nama isiannya.
- **Mencegah perubahan saling menimpa.** Kirim `version` dari `get_event` sebagai `expected_version`. Bila acara sudah berubah sejak dibaca, jawabannya **409**; baca ulang lalu coba lagi. `version` berganti pada setiap penulisan ke acara. Jangan menafsirkan isinya.
- Status dan versi diperiksa saat baris acara terkunci. Draf yang terbit di tengah permintaan tetap ditolak untuk kunci tanpa `events.edit_published`.
- `description_html` dibersihkan di server. Periksa hasilnya di keluaran tool.
- **Email peserta.** Mengubah acara tidak mengirim email baru. Seperti di panel, pengingat terjadwal (H-1 dan menjelang acara) disesuaikan dengan isi dan waktu baru: diperbarui, ditambah, atau dihapus. Mengubah jadwal tidak mengirim ulang pengingat yang sudah terkirim. Beri tahu peserta lewat pengumuman di panel bila perlu.
- `ticket_holder_info` ikut terbaca oleh kunci `events.view`. Jangan menaruh rahasia di sana.
- Setiap perubahan lewat kunci tercatat di log audit dengan nama kuncinya, berisi kolom yang berubah saja.

**Gambar acara.** JPG, PNG, atau WebP, maksimal 3 MB. Untuk kunci API, server juga memeriksa struktur berkas: gambar terpotong, tanpa isi, bersisi lebih dari 8000 piksel, berluas lebih dari 40 megapiksel, atau JPG dengan lebih dari 50 pemindaian ditolak dengan **400**. Server tidak mendekode pikselnya. Berkas disajikan utuh, termasuk metadata seperti lokasi foto. Lewat `upload_event_image` batasnya sekitar 2,9 MB karena base64 harus muat dalam permintaan 4 MB. Untuk berkas besar, kirim langsung:

```sh
curl -fsS -H "X-API-Key: $EVENTIN_API_KEY" -F file=@poster.jpg \
  https://domain-anda.id/api/v1/events/<event_id>/banner
```

### Tahap 1 (storefront & identitas situs)

| Tool | Masukan | Keluaran | Scope | Hint |
| --- | --- | --- | --- | --- |
| `get_storefront` | `revision?`: `"live"`, `"draft"`, atau nomor `>= 0` (bawaan `"live"`) | `config`, `resolved_theme`, `contrast[]`, `live_revision`, `draft_revision`, `head_revision`, `json_schema`, `color_rules` | `storefront.edit` | Baca |
| `update_theme` | `expected_revision`, `tokens{nama: "#rrggbb" \| null}` (≥1), `note?` (≤200) | `draft_revision`, `resolved_theme`, `contrast[]` | `storefront.edit` | Ubah draf |
| `update_seo` | `expected_revision`, `title?` (1–70 \| `null`), `description?` (1–200 \| `null`), `note?` | `draft_revision`, `seo` | `storefront.edit` | Ubah draf |
| `discard_storefront_draft` | `expected_revision` | `live_revision` | `storefront.edit` | Destruktif |
| `preview_storefront` | `revision` (`>= 0`) | `url`, `expires_at` | `storefront.edit` | Buat tautan |
| `publish_storefront` | `revision` (`>= 1`) | `live_revision`, `previous_revision`, `url` | `storefront.publish` | Destruktif |
| `list_storefront_revisions` | `limit?` (1–50, bawaan 20), `before?` (`>= 1`) | `revisions[]`, `next_before` | `storefront.edit` | Baca |
| `rollback_storefront` | `revision` (`0` = bawaan), `expected_live_revision` | `live_revision`, `restored_from` | `storefront.publish` | Destruktif |
| `update_site_identity` | Minimal satu kolom: `app_name?`, `name?`, `description?`, `contact?`. Kedua nama harus satu baris, tanpa karakter kontrol | Identitas lengkap | `storefront.publish` | Destruktif |
| `upload_site_image` | `kind` (`logo`, `icon`, atau `hero`), `image_base64` | Identitas lengkap | `storefront.publish` | Destruktif |
| `delete_site_image` | `kind` (`logo`, `icon`, atau `hero`) | Identitas lengkap | `storefront.publish` | Destruktif |
| `set_hero_visibility` | `hidden` (`true` atau `false`) | Identitas lengkap | `storefront.publish` | Destruktif |
| `export_storefront` | `revision?`: `"live"`, `"draft"`, atau nomor `>= 0` | Dokumen `eventin.storefront` | `storefront.edit` | Baca |
| `import_storefront` | `expected_revision`, `document` | `draft_revision`, `contrast[]`, `reminders[]` | `storefront.edit` | Ubah draf |

Kunci yang hanya punya `storefront.publish` dapat memakai `publish_storefront` dan `rollback_storefront`, tetapi tidak dapat membaca, mengubah, atau membuang draf. Nomor revisi harus diberikan oleh pemegang `storefront.edit`, atau diambil dari `live_revision` dan `previous_revision` pada hasil penerbitan sebelumnya.

### Logo, ikon, dan gambar beranda

- Format yang diterima hanya PNG dan JPG, maksimal 2 MB, dengan sisi 32–3000 piksel dan sisi panjang maksimal 10 kali sisi pendek. Server mendekode isi berkas; SVG, WebP, dan berkas yang isinya tidak sesuai ditolak dengan **400**. JPG progresif dengan lebih dari 50 pemindaian juga ditolak.
- `kind: "hero"` memasang gambar beranda. Gambar yang sama tampil di halaman masuk dan di acara tanpa banner. Sisinya 400–3000 piksel, dengan sisi panjang maksimal 4 kali sisi pendek. Server mengecilkannya menjadi JPG paling besar 1600 piksel dan menghapus metadatanya.
- `set_hero_visibility` dengan `{"hidden": true}` mematikan gambar itu, termasuk ilustrasi bawaan. Berkas unggahan tetap disimpan. Mengunggah gambar baru menampilkannya lagi. REST-nya `PUT /api/v1/organizer/hero`.
- Gambar tautan (`og:image`) memakai banner acara bila ada, lalu gambar beranda, lalu logo, lalu ilustrasi bawaan. Bila gambar dimatikan dan tidak ada logo, tautan tampil tanpa gambar. `robots.txt` mengizinkan perayap membaca `/api/v1/media/site/` dan `/api/v1/media/events/`, dan tetap menutup `/api/` lainnya.
- Judul dan teks beranda mengikuti `name` dan `description` dari `update_site_identity`.
- Server memproses satu gambar pada satu waktu. Bila antreannya lebih dari 10 detik, jawabannya **429**; ulangi sebentar lagi.
- Logo dan ikon disajikan utuh ke publik, termasuk metadata seperti lokasi foto. Hapus metadata yang tidak ingin dibagikan sebelum mengunggah.
- Simpan `app_name` dan `name` lebih dulu. Unggahan sebelum identitas ada dijawab **409**.
- Logo tampil di kepala situs, halaman masuk, panel admin, dan email. Pilih logo yang terbaca di latar terang.
- Ikon dipakai untuk tab browser, `apple-touch-icon`, dan `/site.webmanifest`. Bila ikon kosong, server menurunkannya dari logo. Ikon dijadikan persegi dengan latar putih.
- Perubahan langsung tayang, tercatat di log audit, dan tidak ikut rollback.
- Setiap unggahan mendapat URL baru, jadi gambar baru langsung terlihat. Gambar lama dihapus dari server, tetapi browser atau CDN dapat menyimpan salinannya sampai 24 jam.

Model AI sulit menulis base64 dari berkas besar. Agent yang dapat menjalankan perintah sebaiknya mengirim berkasnya langsung dengan kunci API yang sama, tanpa sesi browser:

```sh
curl -fsS -H "X-API-Key: $EVENTIN_API_KEY" -F file=@logo.png \
  https://domain-anda.id/api/v1/organizer/logo
```

Ganti `/logo` dengan `/icon` atau `/hero`, atau pakai `-X DELETE` tanpa `-F` untuk menghapus.

### Yang sengaja tidak dibuat tool

Eventin sengaja tidak menyediakan tool MCP untuk menerbitkan, menarik, membatalkan, mengarsipkan, atau menghapus acara, mengirim email/pesan, membaca atau mengubah data peserta, check-in, mengelola pengguna, mengubah peran/izin, maupun membuat/mencabut kunci API.

---

## 4. Perilaku Pratinjau, Tema, dan SEO

### Tautan pratinjau

- `preview_storefront` menghasilkan tautan `/#preview=<token>` yang ditandatangani HMAC-SHA256 (berlaku **30 menit**).
- **Token pratinjau berlaku sampai habis waktunya (30 menit) dan tidak bisa dicabut lebih awal.**
- **Pratinjau revisi riwayat (`history`) diperbolehkan**, selain draf aktif dan revisi yang sedang tayang. Pita di bagian atas halaman menunjukkan status revisi tersebut (`belum tayang`, `sedang tayang`, atau `riwayat lama`).
- Endpoint publik `POST /api/v1/storefront/preview` **hanya membuka `revision`, `state`, `css`, dan `seo`**. Catatan perubahan, nama aktor, nama kunci API, dan ID internal tidak pernah diekspos ke endpoint publik.
- Setelah dibuka, token dipindahkan dari fragmen URL ke `sessionStorage` tab tersebut sehingga pengunjung di jendela atau perangkat lain tetap melihat tampilan yang sedang tayang.
- Saat token kedaluwarsa, tab membuang token, melepas tema pratinjau, dan menampilkan `Tautan pratinjau tidak berlaku lagi.` tanpa perlu dimuat ulang.
- Di tab pratinjau, judul halaman `/` memakai judul SEO dari revisi yang dipratinjau, atau judul bawaan bila revisi itu tidak memuat judul SEO. Halaman lain seperti `/privasi` dan `/e/:slug` tetap memakai judulnya sendiri.

### Validasi warna dan kode galat

- Nilai token berupa hex 6 digit (`#rrggbb`). Huruf besar diterima dan disimpan sebagai huruf kecil. `null` mengembalikan token ke warna bawaan; token yang tidak dikirim tidak diubah.
- Token turunan dikunci otomatis: `card_foreground`, `popover_foreground`, `secondary_foreground` = `foreground`; `popover` = `card`; `secondary` = `muted`; `primary_foreground` = `#ffffff`.
- Seluruh kombinasi kontras WCAG dan batas OKLCH (`surface`, `pastel`, `solid`) diperiksa terhadap palet hasil gabungan. Jika melanggar, server menolak dengan HTTP **422** dan mengembalikan semua masalah sekaligus.
- Daftar kode galat storefront didefinisikan sebagai konstanta di `server/internal/lib/storefront/errors.go`:
  `contrast`, `not_pastel`, `unknown_field`, `invalid_hex`, `too_long`, `not_solid`, `surface_too_dark`, `unsupported_schema_version`, `invalid_type`, `invalid_text`, `invalid_json`, `duplicate_key`, `trailing_data`, `unsupported_format`.
- Kode `invalid_hex` dan `unknown_field` tidak muncul lewat `update_theme`. Skema masukan tool menolak hex yang salah dan nama token yang tidak dikenal lebih dulu, dengan pesan berbahasa Inggris berawalan `validating "arguments": …` tanpa status 422. Kedua kode itu muncul lewat REST dan pada isi dokumen `import_storefront`.
- Nilai token yang bukan teks (misalnya angka) menghasilkan `invalid_type` pada `PATCH /api/v1/storefront/draft`, tetapi `invalid_hex` pada isi dokumen impor. Lewat `update_theme`, nilai itu sudah ditolak skema tool.

---

## 5. Contoh Permintaan

### Alur aman mengubah tampilan

Gunakan urutan: **baca → ubah draf → pratinjau → periksa → terbitkan**.

1. **Baca status saat ini** (`get_storefront`): catat `head_revision` sebagai nilai `expected_revision`.
2. **Contoh permintaan bahasa alami ke agent:**
   - *"Ubah situs menjadi biru laut yang tenang, permukaan pastel, tombol solid."*
   - *"Coba ganti aksen menjadi hijau pekat `#2e9663`."* (Server akan menolak dengan `422` karena `not_pastel` dan masalah kontras sehingga agent dapat menawarkan warna pastel.)
   - *"Buatkan tautan pratinjau draf terbaru supaya saya bisa cek di HP."*
   - *"Terbitkan draf yang baru saya cek."*
   - *"Kembalikan ke tampilan sebelumnya."*
   - *"Ekspor tampilan yang sedang tayang agar bisa saya impor ke instalasi uji kedua."*

### Membuat acara dari poster

Kunci membutuhkan `events.view` dan `events.edit`. Lampirkan posternya, lalu minta:

> *"Buat acara dari poster ini dan pasang posternya. Jangan menebak yang tidak tertulis; tanyakan kuota dan batas pendaftaran."*

Agent membaca poster, lalu menjalankan:

1. `create_event`:

   ```json
   {
     "slug": "kajian-akbar-maret",
     "title": "Kajian Akbar: Menata Hati",
     "speaker": "Ustadz Fulan",
     "location": "Masjid Contoh, Jakarta",
     "starts_at": "2027-03-07T09:00:00+07:00",
     "end_time_label": "Dzuhur",
     "timezone": "Asia/Jakarta",
     "registration_opens_at": "2027-02-01T08:00:00+07:00",
     "registration_closes_at": "2027-03-06T20:00:00+07:00",
     "capacity": 300,
     "description_html": "<p>Terbuka untuk umum.</p>"
   }
   ```

2. `upload_event_image` dengan `event_id` dari hasil langkah 1, atau perintah `curl` di atas bila agent dapat menjalankannya.
3. `get_event` untuk mencocokkan hasilnya dengan poster.

Setelah itu, periksa draf di panel dan terbitkan sendiri.

### Contoh palet biru laut yang lolos validasi

```json
{
  "expected_revision": 0,
  "tokens": {
    "background": "#f6f9fc",
    "foreground": "#14304a",
    "primary": "#1d5f8a",
    "primary_deep": "#0f3554",
    "muted": "#e8eff5",
    "muted_foreground": "#4d6273",
    "accent": "#e3eff8",
    "accent_foreground": "#0f3554",
    "border": "#d5e0e9",
    "input": "#748899",
    "ring": "#1d5f8a",
    "brass": "#7a5a1c",
    "gold": "#caa65c"
  },
  "note": "Palet biru laut yang tenang"
}
```

> Saat mengimpor dokumen ke instalasi lain dengan `import_storefront`, tema dan SEO masuk sebagai **draf baru**, sedangkan identitas penyelenggara (`app_name`, `name`, `description`, `contact`, logo, dan ikon) tetap milik instalasi tujuan. Jika dokumen impor memuat SEO, tool mengembalikan `reminders[]` agar agent mengingatkan Anda meninjau ulang judul dan deskripsi SEO.

---

## 6. Pesan Galat dan Batas Laju

### Ringkasan pesan galat

| Status | Arti dan contoh pesan |
| --- | --- |
| **400** | `Masukan memuat karakter yang tidak didukung.` (Misalnya `note` memuat byte NUL. Byte NUL pada judul atau deskripsi SEO dijawab 422 dengan kode `invalid_text`.) |
| **401** | `Kunci API tidak valid, kedaluwarsa, atau dicabut.` (Dikembalikan sebagai HTTP 401 pada `/mcp`.) |
| **403** | Tool Tahap 1: `Kunci ini tidak punya hak <scope>. Minta admin membuat kunci dengan hak itu.` |
| **403** | `Acara ini bukan draf lagi. Kunci ini tidak punya hak events.edit_published untuk mengubahnya.` |
| **403** | `Acara tidak ditemukan atau di luar jangkauan pembuat kunci ini.` (Tool tulis acara.) |
| **403** | `list_events` dan `get_event`: `403: forbidden` bila kunci tidak punya hak `events.view`. `get_event` juga menjawab `403: forbidden` bila `event_id` tidak dikenal, jadi periksa ID-nya sebelum menambah hak kunci. |
| **403** | `Akun Anda dinonaktifkan.` (Akun pembuat kunci nonaktif; dikembalikan sebagai HTTP 403 pada `/mcp`.) |
| **404** | `Revisi <n> tidak ditemukan.` |
| **409** | `Tampilan sudah berubah. Revisi terbaru <n>; baca get_storefront, lalu coba lagi.` |
| **409** | `Acara sudah berubah sejak dibaca. Baca ulang acara, lalu coba lagi.` |
| **422** | Daftar masalah validasi lengkap dengan path dan kode galat, serta nilai terukur dan batasnya bila ada. |
| Tanpa status | `validating "arguments": …` (Masukan tidak sesuai skema tool, sehingga permintaan belum sampai ke REST.) |
| **429** | `Terlalu banyak permintaan. Coba lagi dalam N detik.` (Header `Retry-After` diteruskan ke hasil tool MCP.) |

### Batas laju (rate limit)

| Lapisan | Batas | Cakupan |
| --- | --- | --- |
| Endpoint `/mcp` | 120 permintaan / menit | Per IP (memperlambat tebakan kunci) |
| Endpoint `/mcp` | 60 permintaan / menit | Per kunci API |
| Tulis storefront: ubah/buang draf, impor, terbitkan, rollback | 20 permintaan / menit (gabungan) | Per kunci API |
| Buat tautan pratinjau (`preview_storefront`) | 20 permintaan / menit | Per kunci API |
| `PUT /api/v1/organizer`, `POST`/`DELETE /api/v1/organizer/logo` dan `/icon` (`update_site_identity`, `upload_site_image`, `delete_site_image`), satu kuota bersama | 20 permintaan / menit | Per kunci API |
| Tulis acara: `create_event`, `update_event`, `upload_event_image`, `delete_event_image` beserta rute REST-nya (gabungan) | 20 permintaan / menit | Per kunci API |
| `publish_storefront` + `rollback_storefront` | 10 permintaan / jam (gabungan) | Per kunci API |

Keempat batas 20 permintaan per menit adalah kuota terpisah. Jika kuota tulis storefront habis, `preview_storefront` dan `update_site_identity` tetap bisa dipakai. `publish_storefront` dan `rollback_storefront` memakai kuota tulis storefront sekaligus kuota per jam.

Pada galat **429** untuk tool Tahap 1, `FiberCaller` meneruskan header `Retry-After` ke formatter MCP sehingga agent menerima jumlah detik tunggu secara langsung.

**Keterbatasan yang diketahui:** pembatas laju disimpan **di memori, per replika**. Jika suatu instalasi menjalankan lebih dari satu replika aplikasi, setiap replika menghitung kuota batas lajunya sendiri-sendiri.

---

## 7. Cara Memulihkan Tampilan

### Melalui agent MCP

Membaca status dan riwayat butuh `storefront.edit`, sedangkan `rollback_storefront` butuh `storefront.publish`.

- Panggil `get_storefront` untuk membaca `live_revision`.
- Panggil `list_storefront_revisions` untuk mencari nomor revisi tujuan (`0` berarti tampilan hijau bawaan).
- Panggil `rollback_storefront` dengan `revision` dan `expected_live_revision`.

### Melalui panel admin

Akun Anda membutuhkan izin `storefront.edit` untuk melihat riwayat dan `storefront.publish` untuk memulihkan.

1. Buka **Pengaturan** (`/settings`) → bagian **Riwayat tampilan**.
2. Untuk memeriksa revisi lama terlebih dahulu, klik **Lihat** pada baris revisi (membuka tab pratinjau).
3. Klik **Pulihkan** pada revisi yang diinginkan (atau **Kembali ke tampilan bawaan**), lalu konfirmasi di dialog.
4. Rollback menyalin konfigurasi lama menjadi **revisi baru** yang langsung tayang dan membuang draf aktif. Riwayat lama tidak pernah ditimpa.

> **Catatan:** Perubahan identitas situs melalui `update_site_identity`, `upload_site_image`, dan `delete_site_image` (atau bagian identitas di Pengaturan) **tidak ikut rollback** saat memulihkan revisi tampilan.

Untuk memeriksa siapa yang mengubah atau memulihkan tampilan (termasuk nama kunci API yang dipakai), buka **Pengguna & Hak Akses** (`/system/access`) → tab **Log Audit**.

---

## 8. Tindakan Bila Kunci API Bocor

1. **Cabut kunci segera.** Buka **Pengaturan** (`/settings`) → **Kunci API** → klik **Cabut** pada kunci yang terdampak dan konfirmasi. Permintaan MCP berikutnya langsung ditolak dengan HTTP 401.
2. **Periksa riwayat tampilan.** Di **Pengaturan** → **Riwayat tampilan**, cek apakah ada revisi tidak dikenal yang dibuat oleh kunci tersebut. Bila perlu, pulihkan ke revisi aman terakhir.
3. **Periksa log audit.** Di **Pengguna & Hak Akses** (`/system/access`) → **Log Audit**, tinjau seluruh aktivitas `storefront.*`, `event.create`, dan `event.update`, lalu pastikan identitas situs (`app_name`, `name`, `description`, `contact`, logo, dan ikon) belum diubah.
4. **Periksa akun pembuat kunci.** Jika kebocoran juga melibatkan kredensial akun, nonaktifkan akun atau ganti kata sandinya.
5. **Terbitkan kunci pengganti seperlunya.** Buat kunci baru dengan masa berlaku terbatas (misalnya 30 atau 90 hari) dan hanya berikan scope minimum yang benar-benar diperlukan.
6. **Catatan token pratinjau.** Tautan pratinjau yang sempat dibuat tetap berlaku sampai batas 30 menit dan hanya membuka `revision`, `state`, `css`, serta `seo` (tidak pernah membuka data peserta atau rahasia).
