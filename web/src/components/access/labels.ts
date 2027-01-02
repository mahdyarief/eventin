/** Indonesian labels for the access admin UI. Keys come from the server. */

const MODULE_LABELS: Record<string, string> = {
  events: 'Acara',
  attendees: 'Jamaah',
  checkin: 'Check-in',
  series: 'Berseri',
  master: 'Data master',
  comms: 'Komunikasi',
  reports: 'Laporan',
  storefront: 'Tampilan',
  system: 'Sistem',
}

const AUDIT_ACTION_LABELS: Record<string, string> = {
  'role.create': 'Membuat peran',
  'role.update': 'Mengubah peran',
  'role.delete': 'Menghapus peran',
  'role.permissions': 'Mengubah izin peran',
  'user.role': 'Mengubah peran pengguna',
  'user.disable': 'Menonaktifkan pengguna',
  'user.enable': 'Mengaktifkan pengguna',
  'api_key.create': 'Membuat kunci API',
  'api_key.revoke': 'Mencabut kunci API',
  'event.create': 'Membuat acara',
  'event.update': 'Mengubah acara',
  'storefront.update': 'Mengubah draf tampilan',
  'storefront.discard': 'Membuang draf tampilan',
  'storefront.publish': 'Menerbitkan tampilan',
  'storefront.rollback': 'Memulihkan tampilan',
  'storefront.import': 'Mengimpor tampilan',
  'organizer.update': 'Mengubah identitas situs',
}

export const moduleLabel = (module: string) => MODULE_LABELS[module] ?? module

export const auditActionLabel = (action: string) => AUDIT_ACTION_LABELS[action] ?? action

export const initials = (name: string) =>
  name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0]?.toUpperCase())
    .join('')
