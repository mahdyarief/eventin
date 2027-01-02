/** Ships in web/public; the server's link previews use the same file. */
export const DEFAULT_HERO = '/mosque.webp'

/** The picture of the home page and of pages without their own, or '' when it is turned off. */
export function heroImage(site: { hero_url: string; hero_hidden: boolean }): string {
  if (site.hero_hidden) return ''
  return site.hero_url || DEFAULT_HERO
}
