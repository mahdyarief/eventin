import assert from 'node:assert/strict'
import test from 'node:test'

import { formatHijriDate, splitHijriDate } from './hijri-date.ts'

test('formatHijriDate returns empty string for missing or invalid dates', () => {
  assert.equal(formatHijriDate(null), '')
  assert.equal(formatHijriDate(undefined), '')
  assert.equal(formatHijriDate(''), '')
  assert.equal(formatHijriDate('not-a-date'), '')
  assert.equal(formatHijriDate(new Date('invalid')), '')
  assert.equal(formatHijriDate(Number.NaN), '')
})

test('formatHijriDate formats known ISO date with islamic-umalqura calendar', () => {
  const result = formatHijriDate('2026-12-27T14:35:00Z', 'Asia/Jakarta')
  assert.match(result, /^\d{1,2} .+ \d{4} H$/)
  assert.equal(result, '18 Rajab 1448 H')
})

test('formatHijriDate accepts Date object and epoch timestamp', () => {
  const iso = '2026-12-27T14:35:00Z'
  const dateObj = new Date(iso)
  assert.equal(formatHijriDate(dateObj, 'Asia/Jakarta'), '18 Rajab 1448 H')
  assert.equal(formatHijriDate(dateObj.getTime(), 'Asia/Jakarta'), '18 Rajab 1448 H')
})

test('formatHijriDate respects event timezone across midnight boundary', () => {
  // 2026-12-26T20:00:00Z is 2026-12-27 03:00 in Asia/Jakarta (+07:00),
  // while still 2026-12-26 in UTC.
  const utcDate = formatHijriDate('2026-12-26T20:00:00Z', 'UTC')
  const wibDate = formatHijriDate('2026-12-26T20:00:00Z', 'Asia/Jakarta')
  assert.match(utcDate, /^\d{1,2} .+ \d{4} H$/)
  assert.match(wibDate, /^\d{1,2} .+ \d{4} H$/)
  assert.notEqual(utcDate, wibDate)
})

test('formatHijriDate falls back safely when timezone is invalid', () => {
  const result = formatHijriDate('2026-12-27T14:35:00Z', 'Invalid/Timezone')
  assert.match(result, /^\d{1,2} .+ \d{4} H$/)
})

test('splitHijriDate splits plain dates and leaves any other organizer text whole', () => {
  assert.deepEqual(splitHijriDate('30 Rajab 1448 H'), { day: '30', month: 'Rajab', year: '1448 H' })
  assert.deepEqual(splitHijriDate("1 Rabi'ul Awwal 1449 H"), {
    day: '1',
    month: "Rabi'ul Awwal",
    year: '1449 H',
  })
  for (const text of ['', '30 Rajab 1448', '29–30 Rajab 1448 H', '30 Rajab – 1 Syakban 1448 H'])
    assert.equal(splitHijriDate(text), null)
})
