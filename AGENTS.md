# Aturan pengembangan Eventin

Aturan ini wajib diterapkan di seluruh repositori, termasuk pada pengujian.

- **Clean code.** Gunakan nama yang menjelaskan tujuan, fungsi kecil dengan satu tanggung jawab, dan alur kontrol yang mudah dibaca. Hapus kode mati dan jelaskan alasan keputusan yang tidak terlihat dari kode.
- **Single source of truth (SSOT).** Tetapkan satu sumber utama untuk setiap aturan bisnis, konfigurasi, dan kontrak data. Turunkan nilai lain dari sumber tersebut. Server menentukan hak akses, kuota, dan status tiket.
- **Reusable.** Periksa modul, komponen, hook, dan utilitas yang sudah ada sebelum menulis implementasi baru. Ekstrak perilaku yang sama ke fungsi atau komponen bersama dengan antarmuka yang jelas.
- **Dilarang membuat God file.** Setiap file harus punya satu tanggung jawab yang jelas. Pisahkan tampilan, akses API, logika bisnis, dan penyimpanan data sesuai perannya, walaupun file masih pendek.
- **Maksimal 500 baris per file kode.** Hitung seluruh baris setelah pemformatan, termasuk komentar dan baris kosong. Pecah file berdasarkan tanggung jawab sebelum melewati batas. Jangan memadatkan kode untuk mengakali batas.

Sebelum menyelesaikan perubahan, periksa panjang setiap file kode yang dibuat atau diubah. Jika file lama yang disentuh melebihi 500 baris, pecah file tersebut dan jalankan pengujian terkait untuk memastikan perilakunya tetap sama.

## Percabangan Go, TypeScript dan JSX

- Tangani kondisi khusus dan kegagalan lebih awal dengan guard clause. Hindari blok `if` di dalam `if`, rangkaian `else if` dan ternary bertingkat. Satu `if/else` atau satu ternary sederhana diperbolehkan.
- Beri nama pada keputusan yang berulang. Gunakan fungsi kecil dengan pengembalian awal, tabel pemetaan atau `switch` datar untuk banyak kemungkinan.

## Frontend

- Ikuti [standar desain](DESIGN.md) untuk token, komponen, state wajib, teks UI dan pemeriksaan sebelum mengubah tampilan.
- Batasi `web/src/routes` pada deklarasi route, penjagaan akses, metadata dan komposisi halaman. Letakkan bagian halaman di `components` per fitur, hook di `hooks` dan logika mandiri di `lib`.
- Gunakan `useAppForm` dari `@/hooks/form` untuk formulir. Gunakan `useTextForm` untuk input teks dengan validasi HTML dan konversi nilai saat submit. Pertahankan validasi akhir di server.
- Definisikan kontrak dan skema permintaan di `lib/api/dtos`, model respons di `lib/api/models`, HTTP di `lib/api/services`, lalu query key, opsi dan mutasi TanStack di `lib/api/queries`. Komponen mengonsumsi query atau hook aplikasi.
- Jika pola digunakan beberapa fitur, bagikan primitif di `components/ui`, komposisi di `components/block`, serta hook dan tipe di modul bersama. Komponen generik menerima data, label dan callback melalui props. Simpan detail API dan navigasi di fitur.
- **Aksi lebih dari 2 gunakan menu titik tiga (•••).** Berlaku di semua tempat (kartu, baris tabel, dan toolbar). Tampilkan maksimal 1–2 aksi utama secara langsung, lalu pindahkan sisanya ke dropdown `•••` yang terkelompok dengan separator. Letakkan aksi destruktif di kelompok paling bawah dengan gaya `destructive`.
- **Form pendek (isian sedikit) gunakan modal (Dialog).** Jangan menampilkan form tambah/ubah pendek secara inline di atas tabel atau daftar sehingga mendorong konten ke bawah. Buka form dalam `Dialog` (`@/components/ui/dialog`) dari tombol aksi atau menu baris.
- **Gunakan komponen desain terstandarisasi (@/components/ui/*), jangan primitive HTML (<select>, native checkbox/dialog/button/input).** Pastikan tampilan konsisten di semua tema, termasuk dark mode.

## Backend dan PostgreSQL

- Handler menangani permintaan, otorisasi dan respons. Repository menangani SQL serta transaksi tanpa bergantung pada Fiber. Konfigurasi dibaca di entry point.
- Sebelum menulis atau mengubah SQL, migrasi, skema atau indeks, gunakan panduan `postgres-best-practices` bila tersedia. Tinjau kembali kueri, indeks, penguncian, transaksi dan dampak migrasi sebelum menyelesaikan pekerjaan. Uji perubahan database di PostgreSQL terisolasi.

## Alur kerja

- Untuk fitur baru dan integrasi, susun rencana singkat berisi alur pengguna, batas perubahan, kasus tepi dan uji penerimaan. Periksa roadmap dan selesaikan keputusan produk yang belum jelas bersama pengguna sebelum mengubah perilaku.

- Ikuti [pedoman kontribusi](CONTRIBUTING.md#code-conventions) untuk batas lapisan Go, akses API dari React, format dan urutan impor. Jika memecah modul, pertahankan jalur impor publik dan ekspor yang masih dipakai. Pisahkan konteks, tampilan dan perilaku menurut fungsi.
- Jalankan `make check-size` sebelum staging. Batas ukuran berlaku juga untuk pengujian. Jangan mengedit file hasil generator secara manual.
- Jalankan `make check` sebelum menyerahkan perubahan. Saat mengubah hooks, jalankan juga `make test-hooks`. Gunakan Conventional Commits sesuai [aturan pesan commit](CONTRIBUTING.md#commit-messages).
