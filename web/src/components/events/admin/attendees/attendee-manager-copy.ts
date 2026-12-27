import type { Attendee, AttendeeBulkAction, AttendeeStatusFilter } from '@/lib/api/models/attendee'

export type ConfirmState =
  | { scope: 'single'; mode: AttendeeBulkAction; attendee: Attendee }
  | { scope: 'bulk'; mode: AttendeeBulkAction; ids: string[] }

export const attendeeFilterOptions: { value: AttendeeStatusFilter; label: string }[] = [
  { value: 'all', label: 'Semua status' },
  { value: 'pending', label: 'Menunggu persetujuan' },
  { value: 'not_checked_in', label: 'Belum hadir' },
  { value: 'checked_in', label: 'Hadir' },
  { value: 'checked_out', label: 'Check-out' },
  { value: 'revoked', label: 'Dibatalkan' },
  { value: 'rejected', label: 'Ditolak' },
]

export function confirmCopy(state?: ConfirmState) {
  if (!state) return { title: '', description: '', action: '', destructive: false }
  const isRevoke = state.mode === 'revoke'
  if (state.scope === 'bulk') {
    const count = state.ids.length
    return isRevoke
      ? {
          title: `Cabut ${count} tiket peserta?`,
          description: `${count} tiket yang dipilih akan dinonaktifkan dan tidak dapat digunakan untuk check-in.`,
          action: `Ya, cabut ${count} tiket`,
          destructive: true,
        }
      : {
          title: `Kirim ulang ${count} tiket peserta?`,
          description: `Sistem akan menerbitkan QR dan kode baru untuk ${count} peserta yang dipilih. Seluruh QR lama mereka akan otomatis nonaktif.`,
          action: `Ya, kirim ulang ${count} tiket`,
          destructive: false,
        }
  }
  return isRevoke
    ? {
        title: 'Cabut tiket peserta?',
        description: `Tiket milik ${state.attendee.name} akan dinonaktifkan dan tidak dapat digunakan untuk check-in.`,
        action: 'Ya, cabut tiket',
        destructive: true,
      }
    : {
        title: 'Kirim ulang info tiket?',
        description: `Sistem akan menerbitkan QR dan kode tiket baru untuk ${state.attendee.name}. QR lama akan otomatis nonaktif setelah tindakan ini.`,
        action: 'Ya, terbitkan & kirim',
        destructive: false,
      }
}
