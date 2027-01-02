import { Ticket } from 'lucide-react'
import { Link } from '@tanstack/react-router'
import React from 'react'

import SiteLogo from '@/components/block/common/site-logo'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
} from '@/components/ui/sidebar'
import { getSidebarMenu } from '@/data/sidebar-menu'
import type { Models } from '@/lib/api/models'
import { useOrganizer } from '@/lib/api/queries/organizer'
import type { UserInfo } from '@/types/menu'

import NavMain from './nav-main'
import NavUser from './nav-user'

type AppSidebarProps = React.ComponentProps<typeof Sidebar> & {
  /** The signed-in user from GET /api/v1/me; undefined while it loads. */
  user?: Models.User | null
  /** True when the profile request failed and no data is available. */
  userError?: boolean
  /** Refetches the profile request, wired to the error state's retry. */
  onRetryUser?: () => void
}

export default function AppSidebar({ user, userError, onRetryUser, ...props }: AppSidebarProps) {
  const profile = useOrganizer()
  const userInfo: UserInfo | undefined = user
    ? {
        name: user.name,
        email: user.email,
        avatar: user.image ?? '',
      }
    : undefined

  const menu = getSidebarMenu(user)

  return (
    <Sidebar collapsible="icon" variant="floating" {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" asChild>
              <Link to="/dashboard">
                <SiteLogo
                  alt=""
                  className="h-8 max-w-24 shrink-0 group-data-[collapsible=icon]:max-w-8"
                >
                  <div className="bg-primary text-primary-foreground flex aspect-square size-8 items-center justify-center rounded-lg">
                    <Ticket className="size-5" />
                  </div>
                </SiteLogo>
                <div className="flex flex-col gap-1 leading-none">
                  <span className="truncate font-medium">{profile.app_name}</span>
                  <span className="text-xs">Panel panitia</span>
                </div>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        {menu.groups.map((group) => (
          <NavMain key={group.title} title={group.title} items={group.items} />
        ))}
      </SidebarContent>
      <SidebarFooter>
        <NavUser user={userInfo} userError={userError} onRetryUser={onRetryUser} />
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
