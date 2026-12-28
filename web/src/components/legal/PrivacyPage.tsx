import { Link } from '@tanstack/react-router'

import { LegalPage, type LegalSection } from './LegalPage'

const sections: LegalSection[] = [
  {
    heading: 'Data yang kami kumpulkan',
    body: (
      <>
        <p>Saat Anda membuat akun atau mendaftar acara, kami mencatat:</p>
        <ul>
          <li>nama dan alamat email;</li>
          <li>nomor WhatsApp, bila panitia memintanya;</li>
          <li>jawaban formulir pendaftaran yang disusun panitia acara;</li>
          <li>data anggota keluarga yang Anda daftarkan bersama (nama dan kategori peserta);</li>
          <li>catatan kehadiran: waktu check-in, sesi, dan pengambilan konsumsi.</li>
        </ul>
        <p>Kami tidak meminta data yang tidak dibutuhkan untuk menyelenggarakan acara.</p>
      </>
    ),
  },
  {
    heading: 'Untuk apa data jamaah digunakan',
    body: (
      <ul>
        <li>menerbitkan tiket dan memeriksa kehadiran di lokasi;</li>
        <li>mengatur kuota, area ikhwan/akhwat, dan konsumsi;</li>
        <li>mengirim tiket, pengingat, dan kabar penting acara;</li>
        <li>menyusun sertifikat dan rekap kehadiran program berseri.</li>
      </ul>
    ),
  },
  {
    heading: 'WhatsApp dan email',
    body: (
      <p>
        Nomor WhatsApp dan email hanya dipakai panitia untuk urusan acara yang Anda ikuti, seperti
        tiket, perubahan jadwal, dan pengingat. Kami tidak menjualnya dan tidak memakainya untuk
        iklan pihak lain.
      </p>
    ),
  },
  {
    heading: 'Data keluarga',
    body: (
      <p>
        Bila Anda mendaftarkan anggota keluarga, Anda menyatakan telah mendapat izin mereka atau
        bertindak sebagai wali bagi anak. Data mereka diperlakukan sama dengan data Anda dan ikut
        dianonimkan saat Anda menghapus akun.
      </p>
    ),
  },
  {
    heading: 'Siapa yang dapat melihat data Anda',
    body: (
      <p>
        Hanya panitia yang ditugaskan pada acara terkait, sesuai peran dan izinnya. Petugas check-in
        hanya melihat data yang diperlukan untuk memeriksa tiket. Setiap perubahan hak akses panitia
        tercatat dalam log audit.
      </p>
    ),
  },
  {
    heading: 'Berapa lama data disimpan',
    body: (
      <p>
        Data pendaftaran disimpan selama dibutuhkan untuk acara, sertifikat, dan laporan
        penyelenggaraan. Setelah itu, atau ketika Anda menghapus akun, identitas Anda dianonimkan.
        Angka kehadiran tetap tersimpan tanpa nama, email, atau nomor WhatsApp sehingga tidak lagi
        menunjuk kepada Anda.
      </p>
    ),
  },
  {
    heading: 'Hak Anda dan cara menghapus akun',
    body: (
      <>
        <p>
          Sesuai Undang-Undang Nomor 27 Tahun 2022 tentang Pelindungan Data Pribadi, Anda berhak
          mengakses, memperbaiki, dan meminta penghapusan data pribadi Anda.
        </p>
        <p>
          Untuk menghapus akun, masuk lalu buka halaman{' '}
          <Link to="/member" className="font-bold text-primary underline underline-offset-4">
            Tiket saya
          </Link>
          , pilih <strong>Hapus akun saya</strong>, dan ketik email akun Anda sebagai konfirmasi.
          Nama, email, nomor WhatsApp, dan jawaban formulir pada pendaftaran Anda langsung diganti
          menjadi anonim, tiket tidak berlaku lagi, dan Anda keluar dari semua perangkat.
        </p>
      </>
    ),
  },
  {
    heading: 'Menghubungi kami',
    body: (
      <p>
        Untuk pertanyaan tentang data pribadi, hubungi panitia melalui kontak di bagian bawah
        halaman ini.
      </p>
    ),
  },
]

export function PrivacyPage() {
  return (
    <LegalPage
      title="Kebijakan Privasi"
      intro="Kami menjaga data jamaah sebagai amanah. Halaman ini menjelaskan data apa yang kami simpan, untuk apa, berapa lama, dan bagaimana Anda dapat menghapusnya."
      updated="28 Desember 2026"
      sections={sections}
    />
  )
}
