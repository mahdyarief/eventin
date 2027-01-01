import type { LucideIcon } from 'lucide-react'

export type NavSubItem = {
  title: string
  url: string
  icon?: LucideIcon
}

export type NavMainItem = {
  title: string
  url: string
  icon: LucideIcon
  isActive?: boolean
  items: NavSubItem[]
}

export type NavGroup = {
  title: string
  items: NavMainItem[]
}

export type SidebarMenuData = {
  groups: NavGroup[]
}

export type UserInfo = {
  name: string
  email: string
  avatar: string
}
