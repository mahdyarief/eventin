import { Link } from '@tanstack/react-router'

import { contactLink } from '@/lib/contact-link'

export function StorefrontFooter({ contact }: { contact?: string }) {
  const contactURL = contact && contactLink(contact)
  return (
    <footer className="mt-14 flex flex-wrap items-center justify-between gap-4 border-t pt-6 text-sm text-muted-foreground">
      {contact && (
        <p className="wrap-anywhere">
          Kontak panitia ·{' '}
          {contactURL ? (
            <a className="font-bold text-primary underline underline-offset-4" href={contactURL}>
              {contact}
            </a>
          ) : (
            contact
          )}
        </p>
      )}
      <Link to="/member" className="font-bold text-primary underline-offset-4 hover:underline">
        Tiket saya
      </Link>
    </footer>
  )
}
