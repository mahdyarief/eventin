import {
  Award,
  Book,
  CalendarDays,
  Globe,
  LayoutGrid,
  Mail,
  MapPin,
  Mic,
  Settings,
  ShieldCheck,
  Users,
} from 'lucide-react'

import { PERMISSIONS } from '@/lib/constants/permissions'
import { hasPermission, type UserAccess } from '@/lib/permissions'
import type { NavGroup, NavMainItem, SidebarMenuData } from '@/types/menu'

const NAV_DASHBOARD: NavMainItem = {
  title: 'Acara saya',
  url: '/dashboard',
  icon: CalendarDays,
  isActive: true,
  items: [],
}

const NAV_ATTENDEES: NavMainItem = {
  title: 'Direktori jamaah',
  url: '/attendees',
  icon: Users,
  items: [],
}

const NAV_EMAIL_HISTORY: NavMainItem = {
  title: 'Riwayat pengiriman',
  url: '/email-history',
  icon: Mail,
  items: [],
}

const NAV_PUBLIC: NavMainItem = {
  title: 'Halaman publik',
  url: '/',
  icon: Globe,
  items: [],
}

const NAV_CATEGORIES: NavMainItem = {
  title: 'Kategori',
  url: '/master/categories',
  icon: LayoutGrid,
  items: [],
}

const NAV_SPEAKERS: NavMainItem = {
  title: 'Pemateri',
  url: '/master/speakers',
  icon: Mic,
  items: [],
}

const NAV_SERIES: NavMainItem = {
  title: 'Kajian berseri',
  url: '/series',
  icon: Award,
  items: [],
}

const NAV_LOCATIONS: NavMainItem = {
  title: 'Lokasi',
  url: '/master/locations',
  icon: MapPin,
  items: [],
}

const NAV_SETTINGS: NavMainItem = {
  title: 'Pengaturan',
  url: '/settings',
  icon: Settings,
  items: [],
}

const NAV_ACCESS: NavMainItem = {
  title: 'Pengguna & Hak Akses',
  url: '/system/access',
  icon: ShieldCheck,
  items: [],
}

const NAV_DOCS: NavMainItem = {
  title: 'Dokumentasi',
  url: '/system/docs',
  icon: Book,
  items: [],
}

/** A menu item and the permission it needs; no permission means every user. */
type GatedItem = { item: NavMainItem; permission?: string }
type GatedGroup = { title: string; items: GatedItem[] }

const GATED_GROUPS: GatedGroup[] = [
  {
    title: 'Acara',
    items: [{ item: NAV_DASHBOARD }, { item: NAV_SERIES, permission: PERMISSIONS.SERIES_MANAGE }],
  },
  {
    title: 'Data & Laporan',
    items: [
      { item: NAV_ATTENDEES, permission: PERMISSIONS.ATTENDEES_VIEW },
      { item: NAV_EMAIL_HISTORY, permission: PERMISSIONS.REPORTS_VIEW },
    ],
  },
  {
    title: 'Master',
    items: [
      { item: NAV_CATEGORIES, permission: PERMISSIONS.MASTER_MANAGE },
      { item: NAV_SPEAKERS, permission: PERMISSIONS.MASTER_MANAGE },
      { item: NAV_LOCATIONS, permission: PERMISSIONS.MASTER_MANAGE },
    ],
  },
  {
    title: 'Sistem',
    items: [
      { item: NAV_SETTINGS, permission: PERMISSIONS.SETTINGS_MANAGE },
      { item: NAV_ACCESS, permission: PERMISSIONS.USERS_VIEW },
      { item: NAV_DOCS },
      { item: NAV_PUBLIC },
    ],
  },
]

/** Menu items the user may open; groups left empty are dropped. */
export function getSidebarMenu(user?: UserAccess | null): SidebarMenuData {
  const groups: NavGroup[] = GATED_GROUPS.map((group) => ({
    title: group.title,
    items: group.items
      .filter(({ permission }) => !permission || hasPermission(user, permission))
      .map(({ item }) => item),
  })).filter((group) => group.items.length > 0)
  return { groups }
}
