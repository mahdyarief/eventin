# Aturan pengembangan Eventin

Aturan ini wajib diterapkan di seluruh repositori, termasuk pada pengujian.

- **Clean code.** Gunakan nama yang menjelaskan tujuan, fungsi kecil dengan satu tanggung jawab, dan alur kontrol yang mudah dibaca. Hapus kode mati dan jelaskan alasan keputusan yang tidak terlihat dari kode.
- **Single source of truth (SSOT).** Tetapkan satu sumber utama untuk setiap aturan bisnis, konfigurasi, dan kontrak data. Turunkan nilai lain dari sumber tersebut. Server menentukan hak akses, kuota, dan status tiket.
- **Reusable.** Periksa modul, komponen, hook, dan utilitas yang sudah ada sebelum menulis implementasi baru. Ekstrak perilaku yang sama ke fungsi atau komponen bersama dengan antarmuka yang jelas.
- **Dilarang membuat God file.** Setiap file harus punya satu tanggung jawab yang jelas. Pisahkan tampilan, akses API, logika bisnis, dan penyimpanan data sesuai perannya, walaupun file masih pendek.
- **Maksimal 500 baris per file kode.** Hitung seluruh baris setelah pemformatan, termasuk komentar dan baris kosong. Pecah file berdasarkan tanggung jawab sebelum melewati batas. Jangan memadatkan kode untuk mengakali batas.

Sebelum menyelesaikan perubahan, periksa panjang setiap file kode yang dibuat atau diubah. Jika file lama yang disentuh melebihi 500 baris, pecah file tersebut dan jalankan pengujian terkait untuk memastikan perilakunya tetap sama.
