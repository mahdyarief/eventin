import { MessageCircle } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import {
  buildWhatsAppShareUrl,
  DEFAULT_WHATSAPP_TEMPLATE,
  renderWhatsAppTemplate,
  type WhatsAppTemplateData,
} from '@/lib/whatsapp'

interface WhatsAppShareButtonProps {
  phone?: string | null
  template?: string
  data: WhatsAppTemplateData
  label?: string
  size?: 'sm' | 'md' | 'lg' | 'xs' | 'icon'
  variant?: 'primary' | 'outline' | 'ghost' | 'secondary'
  className?: string
  ariaLabel?: string
}

export function WhatsAppShareButton({
  phone,
  template,
  data,
  label = 'Bagikan ke WhatsApp',
  size = 'sm',
  variant = 'outline',
  className,
  ariaLabel,
}: WhatsAppShareButtonProps) {
  const message = renderWhatsAppTemplate(template?.trim() || DEFAULT_WHATSAPP_TEMPLATE, data)
  const href = buildWhatsAppShareUrl(phone, message)

  return (
    <Button asChild variant={variant} size={size} className={cn(className)}>
      <a href={href} target="_blank" rel="noopener noreferrer" aria-label={ariaLabel ?? label}>
        <MessageCircle />
        {size !== 'icon' && label}
      </a>
    </Button>
  )
}
