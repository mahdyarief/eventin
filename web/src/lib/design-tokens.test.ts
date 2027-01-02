import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

import { contrastRatio, hexToLinear, relativeLuminance } from './color-contrast.ts'

const css = readFileSync(new URL('../styles.css', import.meta.url), 'utf8')

type Tokens = Record<string, string>

/** Declarations of every rule whose selector list contains exactly this selector. */
function tokensOf(selector: string): Tokens {
  const rules = css.replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/([^{};]+)\{([^{}]*)\}/g)
  const matches = [...rules].filter(([, selectors]) =>
    selectors.split(',').some((part) => part.trim() === selector),
  )
  assert.ok(matches.length > 0, `selector ${selector} is missing from styles.css`)
  return Object.fromEntries(
    matches.flatMap(([, , body]) =>
      [...body.matchAll(/--([\w-]+):\s*([^;]+);/g)].map(([, name, value]) => [name, value]),
    ),
  )
}

const theme = "[data-theme='forest-amber']"
const light = { ...tokensOf(':root'), ...tokensOf(theme) }
const scopes: Record<string, Tokens> = {
  light,
  dark: { ...light, ...tokensOf('.dark'), ...tokensOf(`${theme}.dark`) },
  public: { ...light, ...tokensOf('.light-scope') },
}

function oklchToLinear(lightness: number, chroma: number, hue: number) {
  const a = chroma * Math.cos((hue * Math.PI) / 180)
  const b = chroma * Math.sin((hue * Math.PI) / 180)
  const l = (lightness + 0.3963377774 * a + 0.2158037573 * b) ** 3
  const m = (lightness - 0.1055613458 * a - 0.0638541728 * b) ** 3
  const s = (lightness - 0.0894841775 * a - 1.291485548 * b) ** 3
  return [
    4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s,
    -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s,
    -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s,
  ].map((channel) => Math.min(1, Math.max(0, channel)))
}

function luminance(color: string) {
  const oklch = color.match(/^oklch\(([\d.]+) ([\d.]+) ([\d.]+)\)$/)
  // Translucent values fail here on purpose: their contrast depends on what is underneath.
  assert.ok(oklch || /^#[0-9a-f]{6}$/i.test(color), `cannot measure ${color}`)
  return relativeLuminance(
    oklch
      ? oklchToLinear(Number(oklch[1]), Number(oklch[2]), Number(oklch[3]))
      : hexToLinear(color),
  )
}

const TEXT = 4.5
const CONTROL = 3
const pairs: [foreground: string, background: string, minimum: number][] = [
  ['foreground', 'background', TEXT],
  ['muted-foreground', 'background', TEXT],
  ['muted-foreground', 'card', TEXT],
  ['muted-foreground', 'muted', TEXT],
  ['primary-foreground', 'primary', TEXT],
  ['destructive-foreground', 'destructive', TEXT],
  ['destructive', 'background', TEXT],
  ['destructive', 'destructive-soft', TEXT],
  ['success', 'success-soft', TEXT],
  ['success-foreground', 'success', TEXT],
  ['success', 'background', TEXT],
  ['success', 'card', TEXT],
  ['warning', 'warning-soft', TEXT],
  ['warning-foreground', 'warning', TEXT],
  ['warning', 'background', TEXT],
  ['warning', 'card', TEXT],
  ['info', 'info-soft', TEXT],
  ['info-foreground', 'info', TEXT],
  ['info', 'background', TEXT],
  ['input', 'background', CONTROL],
  ['input', 'card', CONTROL],
  ['input', 'popover', CONTROL],
  ['ring', 'background', CONTROL],
]

for (const [scope, tokens] of Object.entries(scopes)) {
  test(`${scope} tokens meet WCAG AA contrast`, () => {
    for (const [foreground, background, minimum] of pairs) {
      const ratio = contrastRatio(luminance(tokens[foreground]), luminance(tokens[background]))
      assert.ok(ratio >= minimum, `${foreground} on ${background}: ${ratio.toFixed(2)}:1`)
    }
  })
}

type StorefrontTokens = {
  tokens: { name: string; default: string; group: string }[]
  derived: { name: string; from?: string; value?: string }[]
  css_order: string[]
  status: Record<string, string>
}

const storefrontTokens = JSON.parse(
  readFileSync(
    new URL('../../../server/internal/lib/storefront/tokens.json', import.meta.url),
    'utf8',
  ),
) as StorefrontTokens

function toHex(color: string): string {
  if (/^#[0-9a-f]{6}$/i.test(color)) return color.toLowerCase()
  const oklch = color.match(/^oklch\(([\d.]+) ([\d.]+) ([\d.]+)\)$/)
  assert.ok(oklch, `cannot convert ${color} to hex`)
  const channels = oklchToLinear(Number(oklch[1]), Number(oklch[2]), Number(oklch[3])).map(
    (linear) => {
      const srgb = linear <= 0.0031308 ? 12.92 * linear : 1.055 * linear ** (1 / 2.4) - 0.055
      return Math.round(Math.min(1, Math.max(0, srgb)) * 255)
        .toString(16)
        .padStart(2, '0')
    },
  )
  return `#${channels.join('')}`
}

test('storefront tokens.json matches public scope defaults and status colors', () => {
  const expected: Record<string, string> = {}
  for (const token of storefrontTokens.tokens) {
    expected[token.name] = token.default.toLowerCase()
  }
  for (const derived of storefrontTokens.derived) {
    expected[derived.name] = derived.value ? derived.value.toLowerCase() : expected[derived.from!]
  }

  for (const [name, hex] of Object.entries(expected)) {
    const cssName = name.replaceAll('_', '-')
    assert.equal(scopes.public[cssName]?.toLowerCase(), hex, `default mismatch for ${cssName}`)
  }

  assert.deepEqual(
    [...storefrontTokens.css_order].sort(),
    Object.keys(expected).sort(),
    'css_order must list every editable and derived token exactly once',
  )

  // Standalone .light-scope block (excluding the shared :root, .light-scope rule).
  const standalone = [
    ...css.replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/([^{};]+)\{([^{}]*)\}/g),
  ].filter(([, selectors]) => selectors.trim() === '.light-scope')
  assert.equal(standalone.length, 1, 'expected exactly one standalone .light-scope rule')
  const lightScopeEntries = [...standalone[0][2].matchAll(/--([\w-]+):\s*([^;]+);/g)].map(
    ([, name, value]) => [name.replaceAll('-', '_'), value.toLowerCase()] as const,
  )
  assert.deepEqual(
    lightScopeEntries.map(([name]) => name),
    storefrontTokens.css_order,
    'standalone .light-scope tokens and order must match tokens.json css_order',
  )
  assert.deepEqual(
    Object.fromEntries(lightScopeEntries),
    expected,
    'standalone .light-scope values must match tokens.json',
  )

  for (const [name, hex] of Object.entries(storefrontTokens.status)) {
    const cssName = name.replaceAll('_', '-')
    const cssValue = scopes.public[cssName]
    assert.ok(cssValue, `missing status token ${cssName} in public scope`)
    assert.equal(toHex(cssValue), hex.toLowerCase(), `status mismatch for ${cssName}`)
  }
})
