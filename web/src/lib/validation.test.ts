import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

import { requiredEnum, requiredNonNegativeInteger, requiredString } from './validation.ts'

const firstMessage = (result: { error?: { issues: { message: string }[] } }) =>
  result.error?.issues[0].message

test('validation messages are Indonesian and name the field', () => {
  assert.equal(firstMessage(requiredString('Email').safeParse('  ')), 'Email wajib diisi.')
  assert.equal(firstMessage(requiredString('Email').safeParse(undefined)), 'Email wajib diisi.')
  assert.equal(firstMessage(requiredNonNegativeInteger('Kuota').safeParse(-1)), 'Kuota minimal 0.')
  assert.equal(
    firstMessage(requiredEnum(['a'], 'status').safeParse('b')),
    'Pilihan status tidak valid.',
  )
})

test('the document declares Indonesian so screen readers pronounce it correctly', () => {
  const html = readFileSync(new URL('../../index.html', import.meta.url), 'utf8')
  assert.match(html, /<html lang="id"/)
})
