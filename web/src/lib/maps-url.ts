const MAPS_ONLY_HOSTS = new Set(['maps.google.com', 'maps.google.co.id', 'maps.app.goo.gl'])
const PATH_SCOPED_HOSTS = new Set([
  'goo.gl',
  'google.com',
  'www.google.com',
  'google.co.id',
  'www.google.co.id',
])

export const MAX_MAPS_URL_LENGTH = 1000

/** Returns true when raw is an HTTPS Google Maps URL without credentials or custom ports. */
export function isSafeGoogleMapsUrl(raw: string): boolean {
  const trimmed = raw.trim()
  if (!trimmed || trimmed.length > MAX_MAPS_URL_LENGTH) return false

  let parsed: URL
  try {
    parsed = new URL(trimmed)
  } catch {
    return false
  }

  if (parsed.protocol !== 'https:' || parsed.username || parsed.password || parsed.port) {
    return false
  }

  const host = parsed.hostname.toLowerCase()
  if (MAPS_ONLY_HOSTS.has(host)) return true
  if (!PATH_SCOPED_HOSTS.has(host)) return false
  return parsed.pathname === '/maps' || parsed.pathname.startsWith('/maps/')
}
