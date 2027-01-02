import type { ReactNode } from 'react'

import { useOrganizer } from '@/lib/api/queries/organizer'
import { cn } from '@/lib/utils'

interface SiteLogoProps {
  /** Height and maximum width; the image keeps its own proportions inside them. */
  className: string
  /** Defaults to the site name; pass "" where the name is already visible beside the logo. */
  alt?: string
  /** The default mark, shown while no logo is uploaded. */
  children: ReactNode
}

/** Uploaded site logo, or the default mark. Logos are drawn for light surfaces, hence the dark-mode plate. */
export default function SiteLogo({ className, alt, children }: SiteLogoProps) {
  const profile = useOrganizer()
  if (!profile.logo_url) return children
  return (
    <img
      src={profile.logo_url}
      alt={alt ?? profile.app_name}
      className={cn('w-auto object-contain dark:rounded-md dark:bg-white dark:p-1', className)}
    />
  )
}
