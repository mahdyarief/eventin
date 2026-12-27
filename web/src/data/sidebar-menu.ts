import {
  IconAward,
  IconCategory,
  IconCalendarEvent,
  IconMail,
  IconMapPin,
  IconMicrophone,
  IconSettings,
  IconUsers,
  IconWorld,
} from '@tabler/icons-react'

import type { NavGroup, NavMainItem, SidebarMenuData } from '@/types/menu'

import { ROLES, type RoleName } from '@/lib/constants/auth'

const NAV_DASHBOARD: NavMainItem = {
  title: 'Acara saya',
  url: '/dashboard',
  icon: IconCalendarEvent,
  isActive: true,
  items: [],
}

const NAV_ATTENDEES: NavMainItem = {
  title: 'Direktori jamaah',
  url: '/attendees',
  icon: IconUsers,
  items: [],
}

const NAV_EMAIL_HISTORY: NavMainItem = {
  title: 'Riwayat pengiriman',
  url: '/email-history',
  icon: IconMail,
  items: [],
}

const NAV_PUBLIC: NavMainItem = {
  title: 'Halaman publik',
  url: '/',
  icon: IconWorld,
  items: [],
}

const NAV_CATEGORIES: NavMainItem = {
  title: 'Kategori',
  url: '/master/categories',
  icon: IconCategory,
  items: [],
}

const NAV_SPEAKERS: NavMainItem = {
  title: 'Pemateri',
  url: '/master/speakers',
  icon: IconMicrophone,
  items: [],
}

const NAV_SERIES: NavMainItem = {
  title: 'Kajian berseri',
  url: '/series',
  icon: IconAward,
  items: [],
}

const NAV_LOCATIONS: NavMainItem = {
  title: 'Lokasi',
  url: '/master/locations',
  icon: IconMapPin,
  items: [],
}

const NAV_SETTINGS: NavMainItem = {
  title: 'Pengaturan',
  url: '/settings',
  icon: IconSettings,
  items: [],
}

const GROUPS_BY_ROLE: Record<RoleName, NavGroup[]> = {
  [ROLES.SUPER_USER]: [
    {
      title: 'Acara',
      items: [NAV_DASHBOARD, NAV_SERIES],
    },
    {
      title: 'Data & Laporan',
      items: [NAV_ATTENDEES, NAV_EMAIL_HISTORY],
    },
    {
      title: 'Master',
      items: [NAV_CATEGORIES, NAV_SPEAKERS, NAV_LOCATIONS],
    },
    {
      title: 'Sistem',
      items: [NAV_SETTINGS, NAV_PUBLIC],
    },
  ],
  [ROLES.USER]: [
    {
      title: 'Acara',
      items: [NAV_DASHBOARD],
    },
    {
      title: 'Sistem',
      items: [NAV_PUBLIC],
    },
  ],
}

const SIDEBAR_MENU: SidebarMenuData = {
  groups: GROUPS_BY_ROLE[ROLES.SUPER_USER],
}

/** Menu for a role; unknown or missing roles use the standard menu. */
export function getSidebarMenu(role?: string): SidebarMenuData {
  const groups = GROUPS_BY_ROLE[role as RoleName] ?? GROUPS_BY_ROLE[ROLES.USER]
  return { groups }
}

export { SIDEBAR_MENU }
