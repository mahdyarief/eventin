import { PERMISSIONS } from '@/lib/constants/permissions'

export interface KeyScopeOption {
  value: string
  label: string
  description: string
}

export const KEY_SCOPE_OPTIONS: ReadonlyArray<KeyScopeOption> = [
  {
    value: PERMISSIONS.EVENTS_VIEW,
    label: 'Lihat acara',
    description:
      'Lihat acara. Agent dapat membaca semua acara, termasuk draf. Data peserta tidak termasuk.',
  },
  {
    value: PERMISSIONS.EVENTS_EDIT,
    label: 'Buat dan ubah draf acara',
    description:
      'Buat dan ubah draf acara. Agent dapat membuat acara draf, mengubah isinya, serta memasang dan menghapus posternya. Acara yang sudah terbit tidak dapat diubah, dan agent tidak dapat menerbitkan acara.',
  },
  {
    value: PERMISSIONS.EVENTS_EDIT_PUBLISHED,
    label: 'Ubah acara terbit',
    description:
      'Ubah acara terbit. Berlaku bila hak Buat dan ubah draf acara juga dipilih. Perubahan isi dan poster langsung terlihat pengunjung, termasuk pada acara yang ditutup, dibatalkan, atau diarsipkan. Status acara tetap tidak dapat diubah.',
  },
  {
    value: PERMISSIONS.STOREFRONT_EDIT,
    label: 'Ubah draf tampilan',
    description: 'Ubah draf tampilan. Agent dapat mengubah draf tema dan SEO sebelum diterbitkan.',
  },
  {
    value: PERMISSIONS.STOREFRONT_PUBLISH,
    label: 'Terbitkan tampilan',
    description:
      'Terbitkan tampilan. Perubahan warna, SEO, dan nama situs langsung terlihat pengunjung. Nama situs juga dipakai di email.',
  },
]

export const DEFAULT_KEY_SCOPES: string[] = [PERMISSIONS.EVENTS_VIEW]

export function keyScopeLabel(scope: string): string {
  return KEY_SCOPE_OPTIONS.find((option) => option.value === scope)?.label ?? scope
}
