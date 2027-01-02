type HeadReader = {
  querySelector: (selector: string) => { getAttribute: (name: string) => string | null } | null
}

function metaContent(doc: HeadReader, selector: string): string {
  return doc.querySelector(selector)?.getAttribute('content')?.trim() ?? ''
}

/**
 * Site identity the server rendered into the head. Using it until the profile loads keeps
 * the default name and logo from flashing on a branded installation.
 */
export function readHeadIdentity(doc: HeadReader): { app_name: string; logo_url: string } {
  return {
    app_name: metaContent(doc, 'meta[property="og:site_name"]'),
    logo_url: metaContent(doc, 'meta[name="site-logo"]'),
  }
}
