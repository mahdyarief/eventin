import { Archive, Ban, Copy, ExternalLink, MoreHorizontal, Trash2 } from 'lucide-react'

import type { LifecycleAction } from '@/components/events/admin/EventLifecycleDialog'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { ManagedEvent } from '@/lib/api/models/admin-event'

type EventCardActionsMenuProps = {
  event: ManagedEvent
  onDuplicate: () => void
  onLifecycle: (action: LifecycleAction) => void
  canViewPublic: boolean
  canCancel: boolean
  canArchive: boolean
  canDeleteDraft: boolean
}

export function EventCardActionsMenu({
  event,
  onDuplicate,
  onLifecycle,
  canViewPublic,
  canCancel,
  canArchive,
  canDeleteDraft,
}: EventCardActionsMenuProps) {
  const hasLifecycleActions = canArchive || canCancel || canDeleteDraft

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="sm" className="px-2" aria-label="Menu aksi lainnya">
          <MoreHorizontal />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-48">
        <DropdownMenuGroup>
          {canViewPublic && (
            <DropdownMenuItem asChild>
              <a href={`/e/${event.slug}`} target="_blank" rel="noreferrer">
                <ExternalLink />
                Lihat acara
              </a>
            </DropdownMenuItem>
          )}
          <DropdownMenuItem onSelect={onDuplicate}>
            <Copy />
            Duplikasi
          </DropdownMenuItem>
        </DropdownMenuGroup>

        {hasLifecycleActions && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              {canArchive && (
                <DropdownMenuItem variant="destructive" onSelect={() => onLifecycle('archive')}>
                  <Archive />
                  Arsipkan
                </DropdownMenuItem>
              )}
              {canCancel && (
                <DropdownMenuItem variant="destructive" onSelect={() => onLifecycle('cancel')}>
                  <Ban />
                  Batalkan
                </DropdownMenuItem>
              )}
              {canDeleteDraft && (
                <DropdownMenuItem variant="destructive" onSelect={() => onLifecycle('delete')}>
                  <Trash2 />
                  Hapus draf
                </DropdownMenuItem>
              )}
            </DropdownMenuGroup>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
