const ALLOWED_TAGS = new Set([
  'p',
  'br',
  'h2',
  'h3',
  'ul',
  'ol',
  'li',
  'blockquote',
  'strong',
  'b',
  'em',
  'i',
  'u',
  's',
  'code',
  'a',
])

const DROPPED_SUBTREES = new Set([
  'script',
  'style',
  'iframe',
  'object',
  'embed',
  'svg',
  'math',
  'noscript',
  'template',
])

function safeHref(raw: string | null): string | null {
  if (!raw) return null
  const trimmed = raw.trim()
  if (!trimmed || trimmed.startsWith('//')) return null
  try {
    const parsed = new URL(trimmed, 'https://eventin.invalid')
    if (
      parsed.protocol === 'https:' ||
      parsed.protocol === 'http:' ||
      parsed.protocol === 'mailto:'
    ) {
      return trimmed
    }
  } catch {
    return null
  }
  return null
}

function applySafeLink(target: Element, source: Element) {
  const href = safeHref(source.getAttribute('href'))
  if (!href) return
  target.setAttribute('href', href)
  target.setAttribute('target', '_blank')
  target.setAttribute('rel', 'noopener noreferrer')
}

function sanitizeNode(node: Node, doc: Document): Node | null {
  if (node.nodeType === Node.TEXT_NODE) {
    return doc.createTextNode(node.textContent ?? '')
  }
  if (node.nodeType !== Node.ELEMENT_NODE) {
    return null
  }
  const el = node as Element
  const tag = el.tagName.toLowerCase()
  if (DROPPED_SUBTREES.has(tag)) {
    return null
  }
  if (!ALLOWED_TAGS.has(tag)) {
    const fragment = doc.createDocumentFragment()
    for (const child of Array.from(el.childNodes)) {
      const clean = sanitizeNode(child, doc)
      if (clean) fragment.appendChild(clean)
    }
    return fragment
  }
  const cleanEl = doc.createElement(tag)
  if (tag === 'a') applySafeLink(cleanEl, el)
  for (const child of Array.from(el.childNodes)) {
    const clean = sanitizeNode(child, doc)
    if (clean) cleanEl.appendChild(clean)
  }
  return cleanEl
}

/**
 * Defense-in-depth client sanitizer matching the server allowlist.
 * Also guards against XSS when rendering rich text in the browser.
 */
export function sanitizeRichHtml(input: string): string {
  if (!input.trim()) return ''
  const parser = new DOMParser()
  const parsed = parser.parseFromString(input, 'text/html')
  const outDoc = document.implementation.createHTMLDocument('')
  const wrapper = outDoc.createElement('div')
  for (const child of Array.from(parsed.body.childNodes)) {
    const clean = sanitizeNode(child, outDoc)
    if (clean) wrapper.appendChild(clean)
  }
  return wrapper.innerHTML.trim()
}

export function safeUrlInput(raw: string): string | null {
  const trimmed = raw.trim()
  if (!trimmed || trimmed.startsWith('//')) return null
  if (/^(https?:\/\/|mailto:)/i.test(trimmed)) return trimmed
  return null
}
