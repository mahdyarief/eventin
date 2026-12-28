import { Link } from '@tanstack/react-router'

import { contactLink } from '@/lib/contact-link'

const linkClass = 'underline-offset-4 hover:underline'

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
      <nav aria-label="Tautan kaki halaman" className="flex flex-wrap items-center gap-x-5 gap-y-2">
        <Link to="/privasi" className={linkClass}>
          Privasi
        </Link>
        <Link to="/ketentuan" className={linkClass}>
          Ketentuan
        </Link>
        <Link to="/member" className={'font-bold text-primary ' + linkClass}>
          Tiket saya
        </Link>
      </nav>
    </footer>
  )
}
