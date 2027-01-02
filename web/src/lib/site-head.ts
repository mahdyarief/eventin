type HeadReader = {
  querySelector: (selector: string) => { getAttribute: (name: string) => string | null } | null
}

function metaContent(doc: HeadReader, selector: string): string {
  return doc.querySelector(selector)?.getAttribute('content')?.trim() ?? ''
}

/** The server writes this name when no identity is saved, which says nothing about the site. */
const UNNAMED_SITE = 'Eventin'

/**
 * Site identity the server rendered into the head. Using it until the profile loads keeps
 * the default name and logo from flashing on a branded installation.
 */
export function readHeadIdentity(doc: HeadReader): { app_name: string; logo_url: string } {
  const siteName = metaContent(doc, 'meta[property="og:site_name"]')
  return {
    app_name: siteName === UNNAMED_SITE ? '' : siteName,
    logo_url: metaContent(doc, 'meta[name="site-logo"]'),
  }
}
