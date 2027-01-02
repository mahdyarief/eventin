import { Link } from '@tanstack/react-router'

import { contactLink } from '@/lib/contact-link'

const linkClass = 'inline-flex min-h-11 items-center underline-offset-4 hover:underline'

export function StorefrontFooter({ name, contact }: { name?: string; contact?: string }) {
  const contactURL = contact && contactLink(contact)
  return (
    <footer className="mt-16 flex flex-col gap-x-10 gap-y-4 border-t pt-8 text-sm sm:mt-20 sm:flex-row sm:items-end sm:justify-between text-muted-foreground">
      <div className="min-w-0 wrap-anywhere">
        {name && <p className="text-lg font-extrabold tracking-tight text-foreground">{name}</p>}
        {contact && (
          <p>
            Kontak panitia ·{' '}
            {contactURL ? (
              <a
                className="inline-flex min-h-11 items-center font-bold text-primary underline underline-offset-4"
                href={contactURL}
              >
                {contact}
              </a>
            ) : (
              contact
            )}
          </p>
        )}
      </div>
      <nav
        aria-label="Tautan kaki halaman"
        className="flex flex-wrap items-center gap-x-6 sm:shrink-0"
      >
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
