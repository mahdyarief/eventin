import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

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

function hexToLinear(hex: string) {
  return [1, 3, 5].map((start) => {
    const channel = Number.parseInt(hex.slice(start, start + 2), 16) / 255
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4
  })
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
  const [r, g, b] = oklch
    ? oklchToLinear(Number(oklch[1]), Number(oklch[2]), Number(oklch[3]))
    : hexToLinear(color)
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

function contrast(first: string, second: string) {
  const [high, low] = [luminance(first), luminance(second)].sort((a, b) => b - a)
  return (high + 0.05) / (low + 0.05)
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
      const ratio = contrast(tokens[foreground], tokens[background])
      assert.ok(ratio >= minimum, `${foreground} on ${background}: ${ratio.toFixed(2)}:1`)
    }
  })
}
