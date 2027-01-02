import assert from 'node:assert/strict'
import test from 'node:test'

import {
  DEFAULT_EVENT_THEME_COLOR,
  resolveThemeColor,
  THEME_COLOR_PRESETS,
  themeColorError,
} from './event-customization.ts'

test('themeColorError accepts an empty value, the default and every preset', () => {
  const colors = ['', DEFAULT_EVENT_THEME_COLOR, ...THEME_COLOR_PRESETS.map(({ value }) => value)]
  for (const color of colors) assert.equal(themeColorError(color), '', color)
})

test('themeColorError explains malformed and unreadable colors', () => {
  assert.match(themeColorError('red'), /hex 6 digit/)
  assert.match(themeColorError('#f5c542'), /terlalu terang/)
  assert.match(themeColorError('#ffffff'), /terlalu terang/)
})

test('themeColorError draws the line at 4.5:1 against white', () => {
  assert.equal(themeColorError('#767676'), '')
  assert.match(themeColorError('#777777'), /terlalu terang/)
})

test('resolveThemeColor falls back to the site primary color', () => {
  assert.equal(resolveThemeColor(' #0F5F73 '), '#0f5f73')
  assert.equal(resolveThemeColor('#f5c542'), 'var(--primary)')
  assert.equal(resolveThemeColor(''), 'var(--primary)')
  assert.equal(resolveThemeColor(undefined), 'var(--primary)')
})
