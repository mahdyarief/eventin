import assert from 'node:assert/strict'
import test from 'node:test'

import { formatEventSchedule, gregorianDateParts, sessionHijriDate } from './event-date.ts'

const dauroh = {
  starts_at: '2027-01-31T02:00:00Z',
  timezone: 'Asia/Jakarta',
  hijri_date: '30 Rajab 1448 H',
  end_time_label: 'Dzuhur',
}

test('formatEventSchedule shows both calendars with the organizer text verbatim', () => {
  assert.equal(
    formatEventSchedule(dauroh),
    'Ahad, 31 Januari 2027 / 30 Rajab 1448 H · 09.00 WIB – Dzuhur',
  )
})

test('formatEventSchedule falls back to the computed Hijri date', () => {
  assert.equal(
    formatEventSchedule({ starts_at: '2026-12-27T02:00:00Z', timezone: 'Asia/Jakarta' }),
    'Ahad, 27 Desember 2026 / 18 Rajab 1448 H · 09.00 WIB',
  )
})

test('sessionHijriDate never computes a date next to an organizer-supplied one', () => {
  assert.equal(sessionHijriDate('2027-01-31T06:00:00Z', dauroh), '30 Rajab 1448 H')
  assert.equal(sessionHijriDate('2027-02-01T02:00:00Z', dauroh), '')
  assert.match(sessionHijriDate('2027-02-01T02:00:00Z', { ...dauroh, hijri_date: '' }), / H$/)
})

test('gregorianDateParts splits the date in the event timezone', () => {
  assert.deepEqual(gregorianDateParts({ ...dauroh, starts_at: '2027-01-30T18:00:00Z' }), {
    weekday: 'Ahad',
    day: '31',
    monthYear: 'Januari 2027',
  })
})
