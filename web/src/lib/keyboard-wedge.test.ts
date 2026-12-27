import assert from 'node:assert/strict'
import test from 'node:test'

import {
  KeyboardWedgeBuffer,
  parseScanCredential,
  shouldIgnoreWedgeTarget,
} from './keyboard-wedge.ts'

function feedSequence(buffer: KeyboardWedgeBuffer, text: string, stepMs: number, startMs = 1000) {
  let time = startMs
  for (const ch of text) {
    buffer.feed({ key: ch, timeStamp: time })
    time += stepMs
  }
  return buffer.feed({ key: 'Enter', timeStamp: time })
}

test('parseScanCredential handles empty and overly long inputs', () => {
  assert.equal(parseScanCredential(''), null)
  assert.equal(parseScanCredential('   \n\t  '), null)
  assert.equal(parseScanCredential('a'.repeat(257)), null)
})

test('parseScanCredential normalizes short ticket codes', () => {
  assert.deepEqual(parseScanCredential('abcd-efgh-jklm'), { code: 'ABCDEFGHJKLM' })
  assert.deepEqual(parseScanCredential('  ab12 cd34 ef56  '), { code: 'AB12CD34EF56' })
})

test('parseScanCredential treats long QR payloads as tokens', () => {
  const token = 'dGhpc19pc19hX3Rlc3RfdG9rZW5fNDNfY2hhcnNfMTI'
  assert.deepEqual(parseScanCredential(`  ${token}\n`), { token })
})

test('KeyboardWedgeBuffer emits fast Enter-terminated scan', () => {
  const buffer = new KeyboardWedgeBuffer({ maxInterKeyMs: 60, minLength: 4 })
  const token = 'QR_TOKEN_123456'
  const result = feedSequence(buffer, token, 15)
  assert.deepEqual(result, { status: 'scan', value: token })
})

test('KeyboardWedgeBuffer ignores slow manual typing', () => {
  const buffer = new KeyboardWedgeBuffer({ maxInterKeyMs: 60, minLength: 4 })
  const result = feedSequence(buffer, 'ABCD1234', 120)
  assert.deepEqual(result, { status: 'ignored' })
})

test('KeyboardWedgeBuffer drops stray slow character before fast scan', () => {
  const buffer = new KeyboardWedgeBuffer({ maxInterKeyMs: 60, minLength: 4 })
  buffer.feed({ key: 'x', timeStamp: 100 })
  const result = feedSequence(buffer, 'ABCD-1234', 18, 1000)
  assert.deepEqual(result, { status: 'scan', value: 'ABCD-1234' })
})

test('KeyboardWedgeBuffer ignores short bursts and modifier keys', () => {
  const buffer = new KeyboardWedgeBuffer({ maxInterKeyMs: 60, minLength: 4 })
  assert.deepEqual(feedSequence(buffer, 'AB', 10), { status: 'ignored' })

  buffer.feed({ key: 'a', timeStamp: 2000, ctrlKey: true })
  buffer.feed({ key: 'b', timeStamp: 2010, metaKey: true })
  buffer.feed({ key: 'c', timeStamp: 2020, altKey: true })
  assert.deepEqual(buffer.feed({ key: 'Enter', timeStamp: 2030 }), { status: 'ignored' })
})

test('shouldIgnoreWedgeTarget skips editable controls except dedicated scanner input', () => {
  const makeTarget = (tagName: string, scanner = false, isContentEditable = false) =>
    ({
      tagName,
      isContentEditable,
      getAttribute: (name: string) => (scanner && name === 'data-scanner-input' ? 'true' : null),
    }) as unknown as EventTarget

  assert.equal(shouldIgnoreWedgeTarget(makeTarget('INPUT')), true)
  assert.equal(shouldIgnoreWedgeTarget(makeTarget('TEXTAREA')), true)
  assert.equal(shouldIgnoreWedgeTarget(makeTarget('SELECT')), true)
  assert.equal(shouldIgnoreWedgeTarget(makeTarget('DIV', false, true)), true)
  assert.equal(shouldIgnoreWedgeTarget(makeTarget('INPUT', true)), false)
  assert.equal(shouldIgnoreWedgeTarget(makeTarget('BUTTON')), false)
  assert.equal(shouldIgnoreWedgeTarget(null), false)
})
