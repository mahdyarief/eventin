import { useQuery } from '@tanstack/react-query'
import { useLocation } from '@tanstack/react-router'
import React from 'react'

import ThemeToggle from '@/components/block/common/theme-toggle'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
} from '@/components/ui/breadcrumb'
import { Separator } from '@/components/ui/separator'
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar'
import { queries } from '@/lib/api/queries'

import AppSidebar from './app-sidebar'

interface SidebarLayoutProps {
  children: React.ReactNode
}

const PAGE_TITLES: Array<[string, string]> = [
  ['/events/new', 'Buat acara'],
  ['/settings', 'Pengaturan'],
  ['/series', 'Kajian berseri'],
  ['/attendees', 'Direktori jamaah'],
  ['/email-history', 'Riwayat pengiriman'],
  ['/master/categories', 'Kategori'],
  ['/master/speakers', 'Pemateri'],
  ['/master/locations', 'Lokasi'],
]

function pageTitle(pathname: string): string | null {
  return PAGE_TITLES.find(([prefix]) => pathname.startsWith(prefix))?.[1] ?? null
}

export default function SidebarLayout({ children }: SidebarLayoutProps) {
  const pathname = useLocation().pathname

  const { data: meData, isError, refetch } = useQuery(queries.auth.profile())

  const page = pageTitle(pathname)

  return (
    <SidebarProvider
      style={
        {
          '--sidebar-width': '19rem',
        } as React.CSSProperties
      }
    >
      <AppSidebar
        user={meData?.data}
        userError={isError && !meData?.data}
        onRetryUser={() => void refetch()}
      />
      <SidebarInset className="min-w-0">
        <header className="bg-background sticky top-0 z-20 flex h-14 shrink-0 items-center gap-2 border-b transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-12">
          <div className="flex w-full items-center justify-between px-4">
            <div className="flex min-w-0 items-center gap-2">
              <SidebarTrigger className="-ml-1" />
              {page && (
                <>
                  <Separator
                    orientation="vertical"
                    className="my-auto mr-2 data-[orientation=vertical]:h-4"
                  />
                  <Breadcrumb>
                    <BreadcrumbList>
                      <BreadcrumbItem>
                        <BreadcrumbPage className="font-medium">{page}</BreadcrumbPage>
                      </BreadcrumbItem>
                    </BreadcrumbList>
                  </Breadcrumb>
                </>
              )}
            </div>
            <div className="flex shrink-0 items-center gap-1">
              <ThemeToggle />
            </div>
          </div>
        </header>
        <div className="flex min-w-0 flex-1 flex-col gap-4 overflow-x-hidden p-4">{children}</div>
      </SidebarInset>
    </SidebarProvider>
  )
}
