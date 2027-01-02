// Selector of the rule the server injects for a live theme (storefront.CSS in Go).
const THEME_RULE_PREFIX = 'html .light-scope{'

type ThemeDocumentLike = {
  querySelectorAll: (selector: string) => Iterable<{ textContent: string | null }>
}

/** True when this document carries a storefront theme; sites on the default look have no rule. */
export function hasStorefrontTheme(doc: ThemeDocumentLike): boolean {
  return Array.from(doc.querySelectorAll('head style')).some((style) =>
    style.textContent?.startsWith(THEME_RULE_PREFIX),
  )
}
