import { Link } from '@tanstack/react-router'

import { LegalPage, type LegalSection } from './LegalPage'

const privacyLink = (
  <Link to="/privasi" className="font-bold text-primary underline underline-offset-4">
    Kebijakan Privasi
  </Link>
)

const sections: LegalSection[] = [
  {
    heading: 'Pendaftaran acara',
    body: (
      <p>
        Isi data dengan benar dan gunakan email yang Anda kelola sendiri. Panitia dapat menolak atau
        membatalkan pendaftaran yang datanya tidak benar atau melanggar ketentuan acara.
      </p>
    ),
  },
  {
    heading: 'Tiket dan kehadiran',
    body: (
      <ul>
        <li>Tiket bersifat pribadi; jangan bagikan kode QR kepada orang lain.</li>
        <li>Bila tiket bocor, ganti tiket dari halaman Tiket saya. Tiket lama langsung mati.</li>
        <li>Patuhi pembagian area ikhwan/akhwat dan arahan petugas di lokasi.</li>
      </ul>
    ),
  },
  {
    heading: 'Pendaftaran keluarga',
    body: (
      <p>
        Anda bertanggung jawab atas kebenaran data anggota keluarga yang Anda daftarkan dan telah
        mendapat izin mereka, atau bertindak sebagai wali bagi anak.
      </p>
    ),
  },
  {
    heading: 'Pesan WhatsApp dan email',
    body: (
      <p>
        Dengan mendaftar, Anda setuju menerima tiket, pengingat, dan kabar penting acara melalui
        email atau WhatsApp. Pesan tersebut hanya terkait acara yang Anda ikuti.
      </p>
    ),
  },
  {
    heading: 'Perubahan dan pembatalan acara',
    body: (
      <p>
        Panitia dapat mengubah jadwal, lokasi, atau kuota bila diperlukan dan akan mengabarkannya
        melalui kontak yang Anda berikan.
      </p>
    ),
  },
  {
    heading: 'Data pribadi dan penghapusan akun',
    body: (
      <p>
        Pengelolaan data Anda dijelaskan dalam {privacyLink}. Anda dapat menghapus akun kapan saja
        dari halaman Tiket saya; data pendaftaran Anda lalu dianonimkan dan tidak dapat dipulihkan.
      </p>
    ),
  },
]

export function TermsPage() {
  return (
    <LegalPage
      title="Ketentuan Layanan"
      intro="Ketentuan ini berlaku saat Anda membuat akun, mendaftar acara, dan menggunakan tiket. Mohon dibaca agar acara berjalan tertib dan nyaman bagi semua jamaah."
      updated="28 Desember 2026"
      sections={sections}
    />
  )
}
