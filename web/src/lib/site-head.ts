type HeadReader = {
  querySelector: (selector: string) => { getAttribute: (name: string) => string | null } | null
}

function metaContent(doc: HeadReader, selector: string): string {
  return doc.querySelector(selector)?.getAttribute('content')?.trim() ?? ''
}

/** The server writes this name when no identity is saved, which says nothing about the site. */
const UNNAMED_SITE = 'Eventin'

/** The server writes this instead of a URL when the site turned its picture off. */
const HERO_HIDDEN = 'none'

type HeadIdentity = { app_name: string; logo_url: string; hero_url: string; hero_hidden: boolean }

/**
 * Site identity the server rendered into the head. Using it until the profile loads keeps
 * the default name, logo and picture from flashing on a branded installation.
 */
export function readHeadIdentity(doc: HeadReader): HeadIdentity {
  const siteName = metaContent(doc, 'meta[property="og:site_name"]')
  const hero = metaContent(doc, 'meta[name="site-hero"]')
  const heroHidden = hero === HERO_HIDDEN
  return {
    app_name: siteName === UNNAMED_SITE ? '' : siteName,
    logo_url: metaContent(doc, 'meta[name="site-logo"]'),
    hero_url: heroHidden ? '' : hero,
    hero_hidden: heroHidden,
  }
}
